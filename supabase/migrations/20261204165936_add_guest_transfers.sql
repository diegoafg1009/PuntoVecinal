-- One-time tickets that move what an anonymous session did to the account that
-- claims them (sign-in from the same device). Only the API (its own database
-- role) touches this table, so RLS is enabled with no policies.
create table public.guest_transfers (
  -- sha256 of the ticket; the ticket itself is never stored.
  token_hash bytea primary key,
  -- The anonymous session the ticket was issued to.
  user_id uuid not null references auth.users (id) on delete cascade,
  expires_at timestamptz not null,
  used_at timestamptz
);

-- Removing long-expired tickets.
create index guest_transfers_expires_at_idx
  on public.guest_transfers (expires_at);

alter table public.guest_transfers enable row level security;
