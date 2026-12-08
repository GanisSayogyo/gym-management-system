//go:build integration

package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("GYM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GYM_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)

	schema := "gym_test_" + strings.ToLower(rand.Text())
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+identifier+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	testConfig := config.Copy()
	testConfig.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, testConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	migrations, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: found %d files, error %v", len(migrations), err)
	}
	for _, path := range migrations {
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}

	return pool
}

func createIntegrationMember(t *testing.T, repo MemberRepository) model.Member {
	t.Helper()
	member, err := repo.Create(t.Context(), model.Member{
		Name:  "Member Test",
		Email: "member@example.test",
	})
	if err != nil {
		t.Fatalf("create member: %v", err)
	}
	return member
}

func TestMemberRepositoryCRUD(t *testing.T) {
	repo := NewMemberRepository(newIntegrationPool(t))
	ctx := t.Context()
	created := createIntegrationMember(t, repo)
	if created.ID == "" || created.Phone != nil {
		t.Fatalf("unexpected created member: %+v", created)
	}

	found, err := repo.FindByID(ctx, created.ID)
	if err != nil || found.Email != created.Email {
		t.Fatalf("find created member: %+v, %v", found, err)
	}
	members, err := repo.FindAll(ctx)
	if err != nil || len(members) != 1 || members[0].ID != created.ID {
		t.Fatalf("list member: %+v, %v", members, err)
	}
	if _, err := repo.Create(ctx, created); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate email: got %v, want %v", err, ErrDuplicate)
	}

	phone := "+62 81234567890"
	created.Name = "Updated Member"
	created.Phone = &phone
	updated, err := repo.Update(ctx, created)
	if err != nil || updated.Name != created.Name || updated.Phone == nil || *updated.Phone != phone {
		t.Fatalf("update member: %+v, %v", updated, err)
	}
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete member: %v", err)
	}
	if _, err := repo.FindByID(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("find deleted member: got %v, want %v", err, ErrNotFound)
	}
	if _, err := repo.FindByID(ctx, "not-a-uuid"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("invalid member ID: got %v, want %v", err, ErrInvalidID)
	}
}

func TestAttendanceRepositoryCheckOutOnlyOnce(t *testing.T) {
	pool := newIntegrationPool(t)
	members := NewMemberRepository(pool)
	attendances := NewAttendanceRepository(pool)
	ctx := t.Context()
	member := createIntegrationMember(t, members)
	checkIn := time.Now().Truncate(time.Second)
	entry, err := attendances.Create(ctx, model.Attendance{MemberID: member.ID, CheckIn: checkIn})
	if err != nil {
		t.Fatalf("check in: %v", err)
	}
	if _, err := attendances.CheckOut(ctx, entry.ID, checkIn.Add(-time.Minute)); !errors.Is(err, ErrCheckViolation) {
		t.Fatalf("check-out before check-in: got %v, want %v", err, ErrCheckViolation)
	}
	if err := members.Delete(ctx, member.ID); !errors.Is(err, ErrForeignKeyViolation) {
		t.Fatalf("delete referenced member: got %v, want %v", err, ErrForeignKeyViolation)
	}

	type outcome struct {
		checkOut time.Time
		err      error
	}
	start := make(chan struct{})
	outcomes := make(chan outcome, 2)
	for _, checkOut := range []time.Time{checkIn.Add(time.Hour), checkIn.Add(2 * time.Hour)} {
		go func() {
			<-start
			_, err := attendances.CheckOut(ctx, entry.ID, checkOut)
			outcomes <- outcome{checkOut: checkOut, err: err}
		}()
	}
	close(start)

	var savedAt time.Time
	conflicts := 0
	for range 2 {
		result := <-outcomes
		switch {
		case result.err == nil:
			savedAt = result.checkOut
		case errors.Is(result.err, ErrAlreadyCheckedOut):
			conflicts++
		default:
			t.Errorf("unexpected check-out error: %v", result.err)
		}
	}
	if savedAt.IsZero() || conflicts != 1 {
		t.Fatalf("want one saved checkout and one conflict, got saved %v and %d conflicts", savedAt, conflicts)
	}

	stored, err := attendances.FindByID(ctx, entry.ID)
	if err != nil || stored.CheckOut == nil || !stored.CheckOut.Equal(savedAt) {
		t.Fatalf("original successful checkout was not preserved: %+v, %v", stored, err)
	}
	if err := attendances.Delete(ctx, entry.ID); err != nil {
		t.Fatalf("delete attendance: %v", err)
	}
	if _, err := attendances.CheckOut(ctx, entry.ID, savedAt); !errors.Is(err, ErrNotFound) {
		t.Fatalf("check-out of deleted attendance: got %v, want %v", err, ErrNotFound)
	}
}

func TestPaymentRepositoryOnePaymentPerMembership(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := t.Context()
	member := createIntegrationMember(t, NewMemberRepository(pool))
	plan, err := NewMembershipPlanRepository(pool).Create(ctx, model.MembershipPlan{
		Name: "Test Plan", Price: 150000, DurationDays: 30, IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	membership, err := NewMembershipRepository(pool).Create(ctx, model.Membership{
		MemberID: member.ID, PlanID: plan.ID, StartDate: start,
		EndDate: start.AddDate(0, 0, 30), Status: "pending",
	})
	if err != nil {
		t.Fatal(err)
	}

	payments := NewPaymentRepository(pool)
	payment := model.Payment{
		MembershipID: membership.ID, Amount: plan.Price, PaymentMethod: "cash", Status: "pending",
	}
	created, err := payments.Create(ctx, payment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := payments.Create(ctx, payment); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("second payment: got %v, want %v", err, ErrDuplicate)
	}
	found, err := payments.FindByMembershipID(ctx, membership.ID)
	if err != nil || found.ID != created.ID {
		t.Fatalf("find original payment: %+v, %v", found, err)
	}
}
