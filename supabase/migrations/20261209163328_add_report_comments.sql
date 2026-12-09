-- Public comments on a report (HU-17). Unlike an aporte, a comment has no photo
-- and never marks "También me afecta".

create table public.report_comments (
  id uuid primary key default gen_random_uuid(),
  report_id uuid not null references public.reports (id) on delete cascade,
  -- Who wrote it: never shown by the API.
  author_id uuid not null references auth.users (id),
  -- Null means "Vecino anónimo".
  author_name text check (length(author_name) between 1 and 40),
  text text not null check (length(text) between 1 and 500),
  created_at timestamptz not null default now()
);

-- Listing the thread of a report, oldest first.
create index report_comments_report_idx
  on public.report_comments (report_id, created_at, id);

-- The comment rate limit counts what one author added recently.
create index report_comments_author_idx
  on public.report_comments (author_id, created_at desc);

-- Only the API's role reads or writes it, like the other report tables.
alter table public.report_comments enable row level security;
