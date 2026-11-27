package subscription

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type familyStatus struct {
	Owner     int64   `json:"owner_id"`
	Members   []int64 `json:"members"`
	CanInvite bool    `json:"can_invite"`
	Active    bool    `json:"active"`
}

func (s *Service) family(ctx context.Context, user int64, action, token string, member int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if action != "" {
			if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(26105, 1)"); err != nil {
				return Result{}, err
			}
		}
		var owner int64
		err := tx.QueryRow(ctx, "SELECT owner_id FROM subscription_family_members WHERE member_id=$1", user).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			owner = user
		} else if err != nil {
			return Result{}, err
		}
		if action == "accept" {
			if owner != user {
				return failure(409, "FAMILY_CONFLICT", "Leave your current family first"), nil
			}
			return acceptFamily(ctx, tx, user, token, now)
		}

		sub, err := currentEntitlement(ctx, tx, owner)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		limit, err := familyMemberLimit(ctx, tx, sub, now)
		if err != nil {
			return Result{}, err
		}
		active := limit > 0
		switch action {
		case "invite":
			if user != owner || !active {
				return failure(409, "FAMILY_CONFLICT", "Only an active family subscription owner can invite"), nil
			}
			return inviteFamily(ctx, tx, owner, limit, now)
		case "leave":
			_, err := tx.Exec(ctx, "DELETE FROM subscription_family_members WHERE member_id=$1 AND owner_id=$2", user, owner)
			return reply(200, map[string]bool{"ok": true}), err
		case "remove":
			if user != owner {
				return failure(403, "ACCESS_DENIED", "Only the family owner can remove members"), nil
			}
			_, err := tx.Exec(ctx, "DELETE FROM subscription_family_members WHERE owner_id=$1 AND member_id=$2", owner, member)
			return reply(200, map[string]bool{"ok": true}), err
		default:
			state := familyStatus{Active: active, Members: []int64{}}
			if owner != user {
				state.Owner = owner
			} else {
				err = tx.QueryRow(ctx, `SELECT ARRAY(SELECT member_id FROM subscription_family_members
					WHERE owner_id=$1 ORDER BY member_id)`, owner).Scan(&state.Members)
				if active || len(state.Members) > 0 {
					state.Owner = owner
				}
				state.CanInvite = active && len(state.Members) < limit
			}
			return reply(200, state), err
		}
	})
}

func familyMemberLimit(ctx context.Context, tx pgx.Tx, sub subscription, now time.Time) (int, error) {
	if !availableExtras(sub, now) {
		return 0, nil
	}
	if sub.Plan == "ultra" {
		return 4, nil
	}
	if sub.Version == 0 || sub.Plan != "family" {
		return 0, nil
	}
	var seats int
	err := tx.QueryRow(ctx, `SELECT greatest(v.seats,t.included_seats) FROM versioned_subscription_options v
		JOIN tariff_versions t ON (t.code,t.version)=(v.tariff_code,v.tariff_version)
		JOIN tariff_budget_periods p ON p.subscription_id=v.subscription_id
		WHERE v.subscription_id=$1 AND p.starts_at <= $2 AND p.ends_at > $2`, sub.ID, now).Scan(&seats)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return max(0, seats-1), err
}

func inviteFamily(ctx context.Context, tx pgx.Tx, owner int64, limit int, now time.Time) (Result, error) {
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM subscription_family_members WHERE owner_id=$1", owner).Scan(&count); err != nil {
		return Result{}, err
	}
	if count >= limit {
		return failure(409, "FAMILY_CONFLICT", "Family limit reached"), nil
	}
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	expires := now.Add(24 * time.Hour)
	if _, err := tx.Exec(ctx, "DELETE FROM subscription_family_invites WHERE owner_id=$1", owner); err != nil {
		return Result{}, err
	}
	_, err := tx.Exec(ctx, "INSERT INTO subscription_family_invites(owner_id,token_hash,expires_at) VALUES($1,$2,$3)", owner, hash[:], expires)
	return reply(201, map[string]any{"token": token, "expires_at": expires}), err
}

func acceptFamily(ctx context.Context, tx pgx.Tx, user int64, token string, now time.Time) (Result, error) {
	hash := sha256.Sum256([]byte(token))
	var owner int64
	err := tx.QueryRow(ctx, "SELECT owner_id FROM subscription_family_invites WHERE token_hash=$1 AND expires_at>$2", hash[:], now).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && owner == user {
		return failure(404, "INVITE_UNAVAILABLE", "Invitation is invalid or expired"), nil
	}
	if err != nil {
		return Result{}, err
	}
	sub, err := currentEntitlement(ctx, tx, owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return failure(404, "INVITE_UNAVAILABLE", "Invitation is invalid or expired"), nil
	}
	if err != nil {
		return Result{}, err
	}
	limit, err := familyMemberLimit(ctx, tx, sub, now)
	if err != nil {
		return Result{}, err
	}
	if limit == 0 {
		return failure(404, "INVITE_UNAVAILABLE", "Invitation is invalid or expired"), nil
	}
	var ownsFamily, ownerIsMember bool
	var members int
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_family_members WHERE owner_id=$1),
		EXISTS(SELECT 1 FROM subscription_family_members WHERE member_id=$2),
		(SELECT count(*) FROM subscription_family_members WHERE owner_id=$2)`, user, owner).Scan(&ownsFamily, &ownerIsMember, &members)
	if err != nil {
		return Result{}, err
	}
	if ownsFamily || ownerIsMember || members >= limit {
		return failure(409, "FAMILY_CONFLICT", "Account or family is unavailable"), nil
	}
	if _, err = tx.Exec(ctx, "INSERT INTO subscription_family_members(owner_id,member_id) VALUES($1,$2)", owner, user); err != nil {
		return Result{}, err
	}
	_, err = tx.Exec(ctx, "DELETE FROM subscription_family_invites WHERE owner_id IN ($1,$2)", owner, user)
	return reply(200, map[string]int64{"owner_id": owner}), err
}
