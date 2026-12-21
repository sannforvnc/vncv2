begin;
set local search_path=zeta,public;
alter table profiles add column contact text;
create table email_queue(
 id bigserial primary key,owner_id uuid not null references profiles,body text not null,
 testing boolean not null default false,candidate bytea, state text not null default 'queued' check(state in ('queued','accepted','dead')),
 attempts int not null default 0,next_run timestamptz not null default now(),created timestamptz not null default now()
);
create index on email_queue(next_run) where state='queued';
create table email_logs(id bigserial primary key,job bigint not null references email_queue,accepted boolean not null,created timestamptz not null default now());
alter table email_queue enable row level security;
alter table email_logs enable row level security;
create function zeta.queue_notification() returns trigger language plpgsql set search_path=zeta,pg_catalog as $$
begin
 if exists(select from settings where service='SMTP2GO') then
 insert into email_queue(owner_id,body) values(new.owner_id,new.body);
 end if;
 return new;
end $$;
create trigger enqueue after insert on notifications for each row execute function zeta.queue_notification();
commit;
