-- Guest transfer tickets and the move of a guest session's activity to an
-- account. The move writes report tables from this module so that it happens in
-- the same transaction that consumes the ticket.

-- name: CreateGuestTransfer :one
-- The database sets the expiry, so that the same clock checks it on claim. It
-- also removes long-expired tickets, so the table stays small without a job.
with cleanup as (
  delete from public.guest_transfers
  where expires_at < now() - interval '1 day'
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

-- name: DeleteAccountSupportsOnGuestReports :exec
-- The account becomes the author of these reports, so its own support goes.
delete from public.report_supports s
using public.reports r
where r.id = s.report_id
  and r.author_id = sqlc.arg(source)
  and s.user_id = sqlc.arg(target);

-- name: MoveReportSupports :exec
update public.report_supports
set user_id = sqlc.arg(target)
where user_id = sqlc.arg(source);

-- name: MoveReports :exec
update public.reports
set author_id = sqlc.arg(target)
where author_id = sqlc.arg(source);

-- name: MoveReportContributions :exec
update public.report_contributions
set author_id = sqlc.arg(target)
where author_id = sqlc.arg(source);
