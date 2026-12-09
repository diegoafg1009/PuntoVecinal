-- Following, notices, notification settings, web push subscriptions, the event
-- fan-out of the worker and the email queue.

-- name: ReportExists :one
SELECT EXISTS (SELECT 1 FROM reports WHERE id = @id)::bool;

-- name: FollowReport :exec
INSERT INTO report_follows (report_id, user_id)
VALUES (@report_id, @user_id)
ON CONFLICT (report_id, user_id) DO NOTHING;

-- name: UnfollowReport :exec
DELETE FROM report_follows
WHERE report_id = @report_id AND user_id = @user_id;

-- name: ListNotices :many
-- One page of the caller's notices, newest update first, continuing after the
-- (updated_at, id) key when one is given. Only the caller's own rows.
SELECT
  n.id,
  n.kind,
  n.count,
  n.status,
  n.author_name,
  n.distance_m,
  n.created_at,
  n.updated_at,
  (n.read_at IS NOT NULL)::bool AS is_read,
  r.id AS report_id,
  r.title AS report_title,
  c.label AS report_category,
  (r.author_id = n.user_id)::bool AS report_mine
FROM notices n
JOIN reports r ON r.id = n.report_id
JOIN categories c ON c.slug = r.category_slug
WHERE n.user_id = @user_id
  AND (
    sqlc.narg('after_updated_at')::timestamptz IS NULL
    OR (n.updated_at, n.id) < (sqlc.narg('after_updated_at')::timestamptz, sqlc.narg('after_id')::uuid)
  )
ORDER BY n.updated_at DESC, n.id DESC
LIMIT @row_limit;

-- name: CountUnreadNotices :one
SELECT count(*)::int FROM notices WHERE user_id = @user_id AND read_at IS NULL;

-- name: MarkNoticeRead :one
-- Only the caller's own notice; a read one keeps its first read time. No row
-- means the notice is unknown or someone else's.
UPDATE notices
SET read_at = COALESCE(read_at, now())
WHERE id = @id AND user_id = @user_id
RETURNING id;

-- name: GetNotificationSettings :one
-- has_zone tells whether the zone is set (sqlc cannot type a nullable
-- coordinate expression).
SELECT
  email_enabled,
  web_push_enabled,
  web_push_asked,
  nearby_enabled,
  (email IS NOT NULL)::bool AS has_email,
  (zone IS NOT NULL)::bool AS has_zone,
  COALESCE(ST_Y(zone::geometry), 0)::float8 AS zone_latitude,
  COALESCE(ST_X(zone::geometry), 0)::float8 AS zone_longitude
FROM notification_settings
WHERE user_id = @user_id;

-- name: UpdateNotificationSettings :execrows
-- Changes only the settings that are given.
UPDATE notification_settings
SET
  email_enabled = COALESCE(sqlc.narg('email_enabled')::bool, email_enabled),
  web_push_enabled = COALESCE(sqlc.narg('web_push_enabled')::bool, web_push_enabled),
  web_push_asked = COALESCE(sqlc.narg('web_push_asked')::bool, web_push_asked),
  nearby_enabled = COALESCE(sqlc.narg('nearby_enabled')::bool, nearby_enabled)
WHERE user_id = @user_id;

-- name: DisableEmail :exec
UPDATE notification_settings SET email_enabled = false WHERE user_id = @user_id;

-- name: SetZone :execrows
UPDATE notification_settings
SET zone = ST_SetSRID(ST_MakePoint(@longitude::float8, @latitude::float8), 4326)::geography
WHERE user_id = @user_id;

-- name: ClearZone :exec
UPDATE notification_settings SET zone = NULL WHERE user_id = @user_id;

-- name: UpsertPushSubscription :exec
-- An endpoint already stored for another neighbor moves to the caller.
INSERT INTO push_subscriptions (endpoint, user_id, p256dh, auth)
VALUES (@endpoint, @user_id, @p256dh, @auth)
ON CONFLICT (endpoint) DO UPDATE
SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth;

-- name: DeleteUserPushSubscription :exec
DELETE FROM push_subscriptions WHERE endpoint = @endpoint AND user_id = @user_id;

-- name: DeletePushSubscriptionByEndpoint :exec
-- The push service said the subscription is gone.
DELETE FROM push_subscriptions WHERE endpoint = @endpoint;

-- name: ListPushSubscriptions :many
SELECT endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = @user_id;

-- name: ClaimEvents :many
-- Runs inside the fan-out transaction: events another worker already holds are
-- skipped, so no event is processed twice.
SELECT id, report_id, kind, actor_id, payload
FROM report_events
WHERE processed_at IS NULL
ORDER BY id
LIMIT @row_limit
FOR UPDATE SKIP LOCKED;

-- name: MarkEventsProcessed :exec
UPDATE report_events SET processed_at = now() WHERE id = ANY(@ids::bigint[]);

-- name: FanOutAporte :many
-- One notice per follower with an account, except the author of the aporte,
-- and the email queue entry of those who want emails (only when the worker can
-- send them). Returns the notices created.
WITH created AS (
  INSERT INTO notices (user_id, report_id, kind, author_name)
  SELECT f.user_id, f.report_id, 'aporte', k.author_name
  FROM report_follows f
  JOIN notification_settings s ON s.user_id = f.user_id
  LEFT JOIN report_contributions k ON k.id = @contribution_id
  WHERE f.report_id = @report_id
    AND f.user_id IS DISTINCT FROM sqlc.narg('actor_id')::uuid
  RETURNING id, user_id, report_id, author_name
), queued AS (
  INSERT INTO email_queue (user_id, report_id, kind, author_name)
  SELECT c.user_id, c.report_id, 'aporte', c.author_name
  FROM created c
  JOIN notification_settings s ON s.user_id = c.user_id
  WHERE @enqueue_email::bool AND s.email_enabled AND s.email IS NOT NULL
)
SELECT id FROM created;

-- name: FanOutStatus :many
-- Like FanOutAporte for a status change, which has no actor.
WITH created AS (
  INSERT INTO notices (user_id, report_id, kind, status)
  SELECT f.user_id, f.report_id, 'status', @status::report_status
  FROM report_follows f
  JOIN notification_settings s ON s.user_id = f.user_id
  WHERE f.report_id = @report_id
  RETURNING id, user_id, report_id, status
), queued AS (
  INSERT INTO email_queue (user_id, report_id, kind, status)
  SELECT c.user_id, c.report_id, 'status', c.status
  FROM created c
  JOIN notification_settings s ON s.user_id = c.user_id
  WHERE @enqueue_email::bool AND s.email_enabled AND s.email IS NOT NULL
)
SELECT id FROM created;

-- name: FanOutComment :many
-- One unread notice per follower and report: a new comment raises its count and
-- moves it to the top; a read one is replaced by a new notice.
INSERT INTO notices (user_id, report_id, kind)
SELECT f.user_id, f.report_id, 'comments'
FROM report_follows f
JOIN notification_settings s ON s.user_id = f.user_id
WHERE f.report_id = @report_id
  AND f.user_id IS DISTINCT FROM sqlc.narg('actor_id')::uuid
ON CONFLICT (user_id, report_id, kind) WHERE read_at IS NULL AND kind IN ('comments', 'support')
DO UPDATE SET count = notices.count + 1, updated_at = now()
RETURNING id;

-- name: FanOutSupport :many
-- Only the author of the report, when they have an account and follow it. The
-- notice shows the current affected count.
INSERT INTO notices (user_id, report_id, kind, count)
SELECT
  r.author_id,
  r.id,
  'support',
  (1 + (SELECT count(*) FROM report_supports s WHERE s.report_id = r.id AND s.user_id <> r.author_id))::int
FROM reports r
JOIN report_follows f ON f.report_id = r.id AND f.user_id = r.author_id
JOIN notification_settings ns ON ns.user_id = r.author_id
WHERE r.id = @report_id
  AND r.author_id IS DISTINCT FROM sqlc.narg('actor_id')::uuid
ON CONFLICT (user_id, report_id, kind) WHERE read_at IS NULL AND kind IN ('comments', 'support')
DO UPDATE SET count = EXCLUDED.count, updated_at = now()
RETURNING id;

-- name: FanOutNearby :many
-- Accounts with "Reportes nuevos cerca" on whose zone is within 300 m of the
-- new report, except its author. The distance is kept as it was when the
-- notice was created.
INSERT INTO notices (user_id, report_id, kind, distance_m)
SELECT s.user_id, r.id, 'nearby', round(ST_Distance(s.zone, r.location))::int
FROM reports r
JOIN notification_settings s
  ON s.nearby_enabled AND s.zone IS NOT NULL AND ST_DWithin(s.zone, r.location, 300)
WHERE r.id = @report_id
  AND s.user_id <> r.author_id
RETURNING id;

-- name: ListPushTargets :many
-- One row per browser to notify for the given notices: not support, and only
-- for accounts with web notifications on.
SELECT
  n.id AS notice_id,
  n.report_id,
  n.kind,
  n.count,
  n.status,
  n.author_name,
  r.title AS report_title,
  p.endpoint,
  p.p256dh,
  p.auth
FROM notices n
JOIN reports r ON r.id = n.report_id
JOIN notification_settings s ON s.user_id = n.user_id AND s.web_push_enabled
JOIN push_subscriptions p ON p.user_id = n.user_id
WHERE n.id = ANY(@ids::uuid[])
  AND n.kind <> 'support'
ORDER BY n.updated_at, n.id;

-- name: ClaimEmailItems :many
-- The items of every group that is due: a group (neighbor and report) is due
-- when nothing new arrived since @quiet_before, or its oldest item is older
-- than @oldest_before, and none of its items is waiting for a retry or leased.
-- The claimed items are leased until @lease_until, so that another worker (or
-- this one, if it dies) does not send them at the same time. Only accounts with
-- emails on and a confirmed email are considered.
WITH due AS (
  SELECT q.user_id, q.report_id
  FROM email_queue q
  JOIN notification_settings s ON s.user_id = q.user_id AND s.email_enabled AND s.email IS NOT NULL
  WHERE q.sent_at IS NULL AND q.dropped_at IS NULL
  GROUP BY q.user_id, q.report_id
  HAVING bool_and(q.next_attempt_at <= @now::timestamptz)
     AND (max(q.created_at) < @quiet_before::timestamptz OR min(q.created_at) < @oldest_before::timestamptz)
  LIMIT @group_limit
), claimed AS (
  UPDATE email_queue q
  SET next_attempt_at = @lease_until::timestamptz
  FROM due
  WHERE q.user_id = due.user_id AND q.report_id = due.report_id
    AND q.sent_at IS NULL AND q.dropped_at IS NULL
    AND q.next_attempt_at <= @now::timestamptz
  RETURNING q.id, q.user_id, q.report_id, q.kind, q.status, q.author_name, q.created_at, q.attempts
)
SELECT
  c.id,
  c.user_id,
  c.report_id,
  c.kind,
  c.status,
  c.author_name,
  c.created_at,
  c.attempts,
  s.email,
  r.title AS report_title
FROM claimed c
JOIN notification_settings s ON s.user_id = c.user_id
JOIN reports r ON r.id = c.report_id
ORDER BY c.user_id, c.report_id, c.created_at, c.id;

-- name: MarkEmailsSent :exec
UPDATE email_queue SET sent_at = @now::timestamptz WHERE id = ANY(@ids::bigint[]);

-- name: MarkEmailsFailed :exec
-- One more failed attempt: retried at @next_attempt_at, or dropped for good
-- once it reached @max_attempts.
UPDATE email_queue
SET
  attempts = attempts + 1,
  next_attempt_at = @next_attempt_at::timestamptz,
  dropped_at = CASE WHEN attempts + 1 >= @max_attempts::int THEN @now::timestamptz END
WHERE id = ANY(@ids::bigint[]);

-- name: DeleteOldEvents :exec
DELETE FROM report_events WHERE processed_at IS NOT NULL AND processed_at < @before::timestamptz;

-- name: DeleteOldEmails :exec
-- Sent or dropped emails, and any that has waited longer than that.
DELETE FROM email_queue WHERE created_at < @before::timestamptz;
