begin;
set local search_path=zeta,public;
alter table integration_controls drop constraint integration_controls_service_check;
alter table integration_controls add check (service in ('SMTP2GO','Fintar','Cloudflare'));
insert into integration_controls(service) values ('Cloudflare');
commit;
