begin;
set local search_path=zeta,public;
alter table email_queue drop constraint email_queue_state_check;
alter table email_queue add check(state in ('queued','sending','accepted','dead','uncertain'));
commit;
