-- Following reports, the notices of an account, notification settings, web push
-- subscriptions and the email queue (HU-23, HU-24, HU-25).
--
-- News is captured by triggers, in the same transaction as the change that
-- causes it, whichever module writes it: each trigger records a follow and/or
-- an event in report_events. The API worker turns events into notices, pushes
-- and emails. Only the API's role reads or writes these tables, so RLS is
-- enabled with no policies, as for the other report tables.

-- Who follows a report. Guests follow too (their follows move to the account
-- on sign-in) but only accounts get notices.
create table public.report_follows (
  report_id uuid not null references public.reports (id) on delete cascade,
  user_id uuid not null references auth.users (id) on delete cascade,
  created_at timestamptz not null default now(),
  primary key (report_id, user_id)
);

-- "Does this neighbor follow it" and the guest transfer.
create index report_follows_user_idx on public.report_follows (user_id);

-- News of a report waiting to become notices. processed_at is set by the
-- worker once its notices exist.
create table public.report_events (
  id bigserial primary key,
  report_id uuid not null references public.reports (id) on delete cascade,
  kind text not null check (kind in ('published', 'status', 'support', 'aporte', 'comment')),
  -- Who caused it; null for a status change.
  actor_id uuid,
  -- status: {"status": ...}; aporte: {"contribution_id": ...}; comment: {"comment_id": ...}.
  payload jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  processed_at timestamptz
);

-- The worker only looks at what is not processed yet.
create index report_events_unprocessed_idx
  on public.report_events (id)
  where processed_at is null;

-- Settings of an account. A row exists only for accounts (kept by a trigger on
-- auth.users below), so "has an account" is a join.
create table public.notification_settings (
  user_id uuid primary key references auth.users (id) on delete cascade,
  -- Copy of the confirmed email of auth.users; null until it is confirmed.
  email text,
  email_enabled boolean not null default true,
  web_push_enabled boolean not null default false,
  -- The first-follow dialog already got an answer.
  web_push_asked boolean not null default false,
  nearby_enabled boolean not null default true,
  -- "Mi zona", null when not set.
  zone extensions.geography(Point, 4326)
);

-- Which accounts have a zone, for the nearby radius query.
create index notification_settings_zone_idx
  on public.notification_settings using gist (zone)
  where zone is not null;

-- What Avisos lists.
create table public.notices (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references auth.users (id) on delete cascade,
  report_id uuid not null references public.reports (id) on delete cascade,
  kind text not null check (kind in ('aporte', 'status', 'comments', 'support', 'nearby')),
  -- Comments grouped in the notice, or the affected count for support.
  count integer not null default 1 check (count >= 1),
  -- The new status, for kind 'status'.
  status public.report_status,
  -- Public name of the author of the aporte, for kind 'aporte'.
  author_name text,
  -- Meters from «Mi zona» to the report when the notice was created, for kind
  -- 'nearby'. Fixed then: moving the zone later does not change it.
  distance_m integer check (distance_m >= 0),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  read_at timestamptz
);

-- One unread notice per neighbor, report and grouped kind: the next comment or
-- support updates it, and reading it frees the slot for a new one.
create unique index notices_open_group
  on public.notices (user_id, report_id, kind)
  where read_at is null and kind in ('comments', 'support');

-- Listing newest first by last update, and the unread count.
create index notices_user_updated_idx
  on public.notices (user_id, updated_at desc, id);
create index notices_user_unread_idx
  on public.notices (user_id)
  where read_at is null;

-- Web push subscriptions of browsers. An endpoint belongs to whoever
-- subscribed last.
create table public.push_subscriptions (
  endpoint text primary key,
  user_id uuid not null references auth.users (id) on delete cascade,
  p256dh text not null,
  auth text not null,
  created_at timestamptz not null default now()
);

create index push_subscriptions_user_idx on public.push_subscriptions (user_id);

-- Aporte and status news waiting to be emailed, grouped per neighbor and report
-- by the worker.
create table public.email_queue (
  id bigserial primary key,
  user_id uuid not null references auth.users (id) on delete cascade,
  report_id uuid not null references public.reports (id) on delete cascade,
  kind text not null check (kind in ('aporte', 'status')),
  status public.report_status,
  author_name text,
  created_at timestamptz not null default now(),
  attempts integer not null default 0,
  next_attempt_at timestamptz not null default now(),
  sent_at timestamptz,
  -- Given up after too many failed deliveries.
  dropped_at timestamptz
);

-- The email sweep reads what is still pending.
create index email_queue_pending_idx
  on public.email_queue (user_id, report_id)
  where sent_at is null and dropped_at is null;

alter table public.report_follows enable row level security;
alter table public.report_events enable row level security;
alter table public.notification_settings enable row level security;
alter table public.notices enable row level security;
alter table public.push_subscriptions enable row level security;
alter table public.email_queue enable row level security;

-- Triggers. They are security definer with an empty search_path so that they
-- run with the same rights whichever role writes the row.

-- A new report: its author follows it and the news "published" is recorded
-- (the worker turns it into nearby notices).
create function public.on_report_inserted() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  insert into public.report_follows (report_id, user_id)
  values (new.id, new.author_id)
  on conflict do nothing;
  insert into public.report_events (report_id, kind, actor_id)
  values (new.id, 'published', new.author_id);
  return new;
end;
$$;

create trigger reports_after_insert
  after insert on public.reports
  for each row execute function public.on_report_inserted();
comment on trigger reports_after_insert on public.reports is
  'Author follows the report; records a published event.';

-- A status change is recorded with the new status, whoever makes it. The guest
-- transfer updates author_id only, so it never fires this.
create function public.on_report_status_changed() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  insert into public.report_events (report_id, kind, payload)
  values (new.id, 'status', jsonb_build_object('status', new.status));
  return new;
end;
$$;

create trigger reports_after_status_update
  after update of status on public.reports
  for each row when (old.status is distinct from new.status)
  execute function public.on_report_status_changed();
comment on trigger reports_after_status_update on public.reports is
  'Records a status event when the status changes.';

-- "También me afecta": the supporter follows the report; the author is told.
-- Removing support does not unfollow.
create function public.on_report_support_inserted() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  insert into public.report_follows (report_id, user_id)
  values (new.report_id, new.user_id)
  on conflict do nothing;
  insert into public.report_events (report_id, kind, actor_id)
  values (new.report_id, 'support', new.user_id);
  return new;
end;
$$;

create trigger report_supports_after_insert
  after insert on public.report_supports
  for each row execute function public.on_report_support_inserted();
comment on trigger report_supports_after_insert on public.report_supports is
  'Supporter follows the report; records a support event.';

-- An aporte (also from joining): its author follows the report again even if
-- they had unfollowed it.
create function public.on_report_contribution_inserted() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  insert into public.report_follows (report_id, user_id)
  values (new.report_id, new.author_id)
  on conflict do nothing;
  insert into public.report_events (report_id, kind, actor_id, payload)
  values (new.report_id, 'aporte', new.author_id,
          jsonb_build_object('contribution_id', new.id));
  return new;
end;
$$;

create trigger report_contributions_after_insert
  after insert on public.report_contributions
  for each row execute function public.on_report_contribution_inserted();
comment on trigger report_contributions_after_insert on public.report_contributions is
  'Aporte author follows the report; records an aporte event.';

-- A comment does not follow the report by itself.
create function public.on_report_comment_inserted() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  insert into public.report_events (report_id, kind, actor_id, payload)
  values (new.report_id, 'comment', new.author_id,
          jsonb_build_object('comment_id', new.id));
  return new;
end;
$$;

create trigger report_comments_after_insert
  after insert on public.report_comments
  for each row execute function public.on_report_comment_inserted();
comment on trigger report_comments_after_insert on public.report_comments is
  'Records a comment event; it does not follow the report.';

-- Keeps one notification_settings row per account and its email in step with
-- Supabase Auth. Linking a guest to an email (HU-21) flips is_anonymous, which
-- creates the row then. Only stable auth.users columns are used.
create function public.sync_notification_settings() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  if new.is_anonymous then
    return new;
  end if;
  insert into public.notification_settings (user_id, email)
  values (new.id, case when new.email_confirmed_at is not null then new.email end)
  on conflict (user_id) do update set email = excluded.email;
  return new;
end;
$$;

create trigger on_auth_user_changed
  after insert or update of is_anonymous, email, email_confirmed_at on auth.users
  for each row execute function public.sync_notification_settings();
-- (No `comment on trigger` here: the migration role does not own auth.users.)

-- Rows for the accounts that already exist.
insert into public.notification_settings (user_id, email)
select id, case when email_confirmed_at is not null then email end
from auth.users
where not is_anonymous
on conflict (user_id) do nothing;
