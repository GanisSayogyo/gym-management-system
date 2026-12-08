//go:build integration

package tests

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/app/service"
	"github.com/GanisSayogyo/gym-management-system/config"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/route"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGymAPI(t *testing.T) {
	pool := apiTestPool(t)
	ctx := t.Context()
	users := repository.NewUserRepository(pool)
	members := repository.NewMemberRepository(pool)
	password := rand.Text()
	hash, err := helper.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	createUser := func(username, role string) model.User {
		t.Helper()
		user, err := users.Create(ctx, model.User{Username: username, FullName: username, PasswordHash: hash, Role: role})
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	admin := createUser("api-admin", "admin")
	firstTrainer := createUser("first-trainer", "trainer")
	otherTrainer := createUser("other-trainer", "trainer")
	spareTrainer := createUser("spare-trainer", "trainer")

	location := time.FixedZone("gym", 7*60*60)
	secret := rand.Text() + rand.Text()
	app := config.NewApp(slog.New(slog.NewTextHandler(io.Discard, nil)), pool, route.Dependencies{
		JWTSecret:   secret,
		Auth:        service.NewAuthService(users, secret, time.Hour),
		Plans:       service.NewMembershipPlanService(repository.NewMembershipPlanRepository(pool)),
		Members:     service.NewMemberService(members),
		Memberships: service.NewMembershipService(pool, location),
		Trainers:    service.NewTrainerService(repository.NewTrainerRepository(pool), users),
		Schedules:   service.NewTrainingScheduleService(pool),
		Attendances: service.NewAttendanceService(
			repository.NewAttendanceRepository(pool), members, repository.NewMembershipRepository(pool), location,
		),
	})

	request := func(token, method, path string, body any, want int) []byte {
		t.Helper()
		var content io.Reader
		if body != nil {
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			content = bytes.NewReader(data)
		}

		req := httptest.NewRequest(method, "/api/v1"+path, content)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req, 6000)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: expected %d, got %d: %s", method, path, want, res.StatusCode, data)
		}
		return data
	}

	login := func(user model.User) string {
		t.Helper()
		body := request("", "POST", "/auth/login", model.LoginRequest{Username: user.Username, Password: password}, 200)
		result := readData[model.LoginResponse](t, body)
		if result.Token == "" || result.User.ID != user.ID {
			t.Fatal("login did not return the expected identity")
		}
		return result.Token
	}

	adminToken := login(admin)
	firstToken := login(firstTrainer)
	otherToken := login(otherTrainer)
	request("", "GET", "/auth/me", nil, 401)
	profileData := request(firstToken, "GET", "/auth/me", nil, 200)
	profile := readData[model.User](t, profileData)
	if profile.ID != firstTrainer.ID || bytes.Contains(profileData, []byte(hash)) || bytes.Contains(profileData, []byte("password_hash")) {
		t.Fatal("/auth/me did not return the expected public profile")
	}
	request(firstToken, "GET", "/members", nil, 403)

	member := readData[model.Member](t, request(adminToken, "POST", "/members", map[string]any{
		"name": "Member Test", "email": "api-member@example.test", "phone": "081234567890",
	}, 201))
	memberPath := "/members/" + member.ID
	updatedMember := readData[model.Member](t, request(adminToken, "PATCH", memberPath, map[string]any{"phone": nil}, 200))
	if updatedMember.Phone != nil || updatedMember.Email != member.Email {
		t.Fatalf("PATCH must clear phone and preserve email, got %+v", updatedMember)
	}
	request(adminToken, "PATCH", memberPath, map[string]any{"name": nil}, 422)

	plan := readData[model.MembershipPlan](t, request(adminToken, "POST", "/membership-plans", map[string]any{
		"name": "Paket bulanan uji", "price": 150000, "duration_days": 30,
	}, 201))
	newMembership := func(start string) model.Membership {
		t.Helper()
		return readData[model.Membership](t, request(adminToken, "POST", "/memberships", model.CreateMembershipRequest{
			MemberID: member.ID, PlanID: plan.ID, StartDate: start,
		}, 201))
	}

	membership := newMembership("")
	membershipPath := "/memberships/" + membership.ID
	request(adminToken, "GET", "/memberships?member_id="+member.ID, nil, 200)
	request(adminToken, "PATCH", membershipPath+"/status", model.StatusRequest{Status: "active"}, 409)
	request(adminToken, "POST", "/attendances/check-in", model.CheckInRequest{MemberID: member.ID}, 409)

	newPayment := func(membershipID string) model.Payment {
		t.Helper()
		return readData[model.Payment](t, request(adminToken, "POST", "/payments", model.CreatePaymentRequest{
			MembershipID: membershipID, PaymentMethod: "cash", Amount: plan.Price,
		}, 201))
	}
	payment := newPayment(membership.ID)
	request(adminToken, "GET", "/payments?membership_id="+membership.ID, nil, 200)
	request(adminToken, "POST", "/payments", model.CreatePaymentRequest{
		MembershipID: membership.ID, PaymentMethod: "cash", Amount: plan.Price,
	}, 409)
	paid := readData[model.Payment](t, request(adminToken, "PATCH", "/payments/"+payment.ID+"/status", model.StatusRequest{Status: "paid"}, 200))
	active := readData[model.Membership](t, request(adminToken, "GET", membershipPath, nil, 200))
	if paid.Status != "paid" || paid.PaidAt == nil || active.Status != "active" {
		t.Fatalf("payment did not activate membership: %+v, %+v", paid, active)
	}

	oldMembership := newMembership(time.Now().In(location).AddDate(0, 0, -35).Format(time.DateOnly))
	oldPayment := newPayment(oldMembership.ID)
	request(adminToken, "PATCH", "/payments/"+oldPayment.ID+"/status", model.StatusRequest{Status: "paid"}, 409)
	afterRollback := readData[model.Payment](t, request(adminToken, "GET", "/payments/"+oldPayment.ID, nil, 200))
	afterMembership := readData[model.Membership](t, request(adminToken, "GET", "/memberships/"+oldMembership.ID, nil, 200))
	if afterRollback.Status != "pending" || afterRollback.PaidAt != nil || afterMembership.Status != "pending" {
		t.Fatalf("failed activation changed stored data: %+v, %+v", afterRollback, afterMembership)
	}

	entry := readData[model.Attendance](t, request(adminToken, "POST", "/attendances/check-in", model.CheckInRequest{MemberID: member.ID}, 201))
	entryPath := "/attendances/" + entry.ID
	request(adminToken, "GET", "/attendances?member_id="+member.ID, nil, 200)
	checkedOut := readData[model.Attendance](t, request(adminToken, "PATCH", entryPath+"/check-out", nil, 200))
	request(adminToken, "PATCH", entryPath+"/check-out", nil, 409)
	stored := readData[model.Attendance](t, request(adminToken, "GET", entryPath, nil, 200))
	if checkedOut.CheckOut == nil || stored.CheckOut == nil || !stored.CheckOut.Equal(*checkedOut.CheckOut) {
		t.Fatal("repeat checkout did not preserve the first timestamp")
	}

	if _, err := pool.Exec(ctx, `
		UPDATE memberships
		SET start_date = CURRENT_DATE - 32, end_date = CURRENT_DATE - 2
		WHERE id = $1`, membership.ID); err != nil {
		t.Fatal(err)
	}
	request(adminToken, "POST", "/attendances/check-in", model.CheckInRequest{MemberID: member.ID}, 409)
	expired := readData[model.Membership](t, request(adminToken, "GET", membershipPath, nil, 200))
	if expired.Status != "expired" {
		t.Fatalf("membership detail shows %q after end_date", expired.Status)
	}
	history := readData[[]model.Membership](t, request(adminToken, "GET", "/memberships?member_id="+member.ID, nil, 200))
	foundExpired := false
	for _, item := range history {
		if item.ID == membership.ID && item.Status == "expired" {
			foundExpired = true
		}
	}
	if !foundExpired {
		t.Fatal("membership history does not show expired membership")
	}
	request(adminToken, "PATCH", membershipPath+"/status", model.StatusRequest{Status: "active"}, 409)
	request(adminToken, "PATCH", membershipPath+"/status", model.StatusRequest{Status: "expired"}, 200)
	persisted, err := repository.NewMembershipRepository(pool).FindByID(ctx, membership.ID)
	if err != nil || persisted.Status != "expired" {
		t.Fatalf("expiration was not saved: %+v, %v", persisted, err)
	}

	newTrainer := func(user model.User) model.Trainer {
		t.Helper()
		return readData[model.Trainer](t, request(adminToken, "POST", "/trainers", model.TrainerRequest{UserID: user.ID}, 201))
	}
	first := newTrainer(firstTrainer)
	other := newTrainer(otherTrainer)
	spare := newTrainer(spareTrainer)
	request(adminToken, "PUT", "/trainers/"+spare.ID, model.TrainerRequest{UserID: spareTrainer.ID}, 200)
	request(adminToken, "DELETE", "/trainers/"+spare.ID, nil, 204)
	ownProfiles := readData[[]model.Trainer](t, request(firstToken, "GET", "/trainers", nil, 200))
	if len(ownProfiles) != 1 || ownProfiles[0].ID != first.ID {
		t.Fatal("trainer list leaked another trainer profile")
	}
	request(firstToken, "GET", "/trainers/"+first.ID, nil, 200)
	request(firstToken, "GET", "/trainers/"+other.ID, nil, 403)

	start := time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour)
	slot := model.TrainingScheduleRequest{
		MemberID: member.ID, TrainerID: first.ID, StartAt: start, EndAt: start.Add(time.Hour),
	}
	schedule := readData[model.TrainingSchedule](t, request(adminToken, "POST", "/training-schedules", slot, 201))
	schedulePath := "/training-schedules/" + schedule.ID
	request(adminToken, "POST", "/training-schedules", slot, 409)
	request(adminToken, "PUT", schedulePath, slot, 200)
	detail := readData[model.TrainingScheduleDetail](t, request(firstToken, "GET", schedulePath, nil, 200))
	if detail.Member.ID != member.ID || detail.Member.Name != member.Name {
		t.Fatal("schedule detail omits the scheduled member")
	}
	request(otherToken, "GET", schedulePath, nil, 403)
	request(otherToken, "PATCH", schedulePath+"/status", model.StatusRequest{Status: "completed"}, 403)
	items := readData[[]model.TrainingSchedule](t, request(firstToken, "GET", "/training-schedules", nil, 200))
	if len(items) != 1 || items[0].ID != schedule.ID {
		t.Fatal("trainer did not get the expected schedule")
	}
	request(firstToken, "PATCH", schedulePath+"/status", model.StatusRequest{Status: "completed"}, 200)

	slot.StartAt, slot.EndAt = slot.EndAt, slot.EndAt.Add(time.Hour)
	adjacent := readData[model.TrainingSchedule](t, request(adminToken, "POST", "/training-schedules", slot, 201))
	adjacentPath := "/training-schedules/" + adjacent.ID
	request(adminToken, "PATCH", adjacentPath+"/status", model.StatusRequest{Status: "cancelled"}, 200)
	request(adminToken, "PATCH", adjacentPath+"/status", model.StatusRequest{Status: "completed"}, 409)
	request(adminToken, "DELETE", adjacentPath, nil, 204)
}

func readData[T any](t *testing.T, body []byte) T {
	t.Helper()
	var response struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}

func apiTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("GYM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GYM_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)

	schema := "gym_api_test_" + strings.ToLower(rand.Text())
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+identifier+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	cfg = cfg.Copy()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	paths, err := filepath.Glob("../migrations/*.up.sql")
	if err != nil || len(paths) == 0 {
		t.Fatalf("find migrations: %d files, %v", len(paths), err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(data)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
	return pool
}
