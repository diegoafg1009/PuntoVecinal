-- Guest transfer tickets and the move of a guest session's activity to an
-- account. The move writes report tables from this module so that it happens in
-- the same transaction that consumes the ticket.

-- name: CreateGuestTransfer :one
-- The database sets the expiry, so that the same clock checks it on claim. It
-- also removes long-expired tickets and the user's earlier unused ones, so each
-- guest has at most one usable ticket and the table stays small without a job.
with cleanup as (
  delete from public.guest_transfers
  where expires_at < now() - interval '1 day'
     or (user_id = sqlc.arg(user_id) and used_at is null)
)
insert into public.guest_transfers (token_hash, user_id, expires_at)
values (sqlc.arg(token_hash), sqlc.arg(user_id), now() + interval '1 hour')
returning expires_at;

-- name: ConsumeGuestTransfer :one
-- Checks that the ticket exists, is unused and has not expired, and marks it
-- used, in one statement: of two simultaneous claims only one gets a row.
update public.guest_transfers
set used_at = now()
where token_hash = sqlc.arg(token_hash)
  and used_at is null
  and expires_at > now()
returning user_id;

-- name: DeleteDuplicateGuestSupports :exec
-- Drops guest support on reports the account already supports or authored.
delete from public.report_supports s
where s.user_id = sqlc.arg(source)
  and (
    exists (
      select 1 from public.report_supports t
      where t.report_id = s.report_id and t.user_id = sqlc.arg(target)
    )
    or exists (
      select 1 from public.reports r
      where r.id = s.report_id and r.author_id = sqlc.arg(target)
    )
  );

-- name: MoveReportSupports :exec
update public.report_supports
set user_id = sqlc.arg(target)
where user_id = sqlc.arg(source);

-- name: MoveReports :exec
update public.reports
set author_id = sqlc.arg(target)
where author_id = sqlc.arg(source);

-- name: DeleteAccountSupportsOnOwnReports :exec
-- Runs after MoveReports: the account is now the author of the guest's
-- reports, so its own support on them goes, including support added while the
-- move was running.
delete from public.report_supports s
using public.reports r
where r.id = s.report_id
  and r.author_id = sqlc.arg(target)
  and s.user_id = sqlc.arg(target);

-- name: MoveReportContributions :exec
update public.report_contributions
set author_id = sqlc.arg(target)
where author_id = sqlc.arg(source);

-- name: MoveReportComments :exec
update public.report_comments
set author_id = sqlc.arg(target)
where author_id = sqlc.arg(source);

-- name: MoveReportFollows :exec
-- The guest's follows go to the account in one statement; follows the account
-- already has are kept as they are, so nobody follows a report twice.
with moved as (
  delete from public.report_follows f
  where f.user_id = sqlc.arg(source)
  returning f.report_id, f.created_at
)
insert into public.report_follows (report_id, user_id, created_at)
select report_id, sqlc.arg(target), created_at from moved
on conflict (report_id, user_id) do nothing;
