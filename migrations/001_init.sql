create extension if not exists "pgcrypto";

create table if not exists guests (
  id uuid primary key,
  phone_e164 text not null unique,
  full_name text,
  language text default 'fr',
  created_at timestamptz not null default now()
);

create table if not exists conversations (
  id uuid primary key,
  guest_id uuid not null references guests(id),
  status text not null default 'open',
  assigned_to text,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists messages (
  id uuid primary key,
  conversation_id uuid not null references conversations(id),
  direction text not null,
  provider text not null,
  provider_message_id text,
  body text,
  status text not null,
  error_code text,
  error_message text,
  raw_payload jsonb,
  created_at timestamptz not null default now()
);

create unique index if not exists uq_provider_message
on messages(provider, provider_message_id)
where provider_message_id is not null;

create table if not exists faq_entries (
  id uuid primary key,
  slug text not null unique,
  language text not null default 'fr',
  question text not null,
  answer text not null,
  enabled boolean not null default true
);

create index if not exists idx_conversations_guest_status on conversations(guest_id, status);
create index if not exists idx_messages_conversation_created on messages(conversation_id, created_at);
