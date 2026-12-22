begin;
set local search_path=zeta,public;
create table integration_controls(
 service text primary key check(service in ('SMTP2GO','Fintar')),
 paused boolean not null default false,
 changed timestamptz not null default now()
);
alter table integration_controls enable row level security;
insert into integration_controls(service) values('SMTP2GO'),('Fintar');
commit;
