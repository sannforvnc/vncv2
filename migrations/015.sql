begin;
set local search_path=zeta,public;
-- Legacy user archives are never promoted. Drain old runtimes before migrating.
do $$ begin
 if exists(select from emulator_sessions) then raise exception 'Stop legacy emulator sessions first'; end if;
end $$;
create table j2me_games(id uuid primary key default gen_random_uuid(),title text not null,description text not null,category text not null,instructions text not null,cover text not null default '',archived boolean not null default false);
create table j2me_game_versions(id uuid primary key default gen_random_uuid(),game uuid not null references j2me_games,version text not null,uploader uuid not null references profiles,created timestamptz default now(),state text not null check(state in ('UPLOADED','SCANNING','QUARANTINED','SCAN_FAILED','APPROVED','PUBLISHED','DISABLED','REJECTED')),unique(game,version));
create table j2me_game_files(version uuid references j2me_game_versions,kind text check(kind in ('jar','jad','source')),filename text not null,bytes int not null,sha256 text not null,object_key text not null,primary key(version,kind));
create table j2me_game_scans(id bigserial primary key,version uuid not null references j2me_game_versions,created timestamptz default now(),result text not null,passed boolean not null);
create index on j2me_game_scans(version,id);
create table j2me_game_approvals(id bigserial primary key,version uuid not null references j2me_game_versions,actor uuid not null references profiles,created timestamptz default now(),action text not null,note text not null);
create table j2me_network_profiles(version uuid primary key references j2me_game_versions,endpoints text[] not null default '{}',kib int not null default 64 check(kib between 8 and 512));
create table j2me_game_templates(version uuid primary key references j2me_game_versions,product int references products,customer uuid references profiles,level text references levels,compatibility text not null default '',profile text default 'FreeJ2ME',screen text default '240x320',layout text default 'dpad',memory_mb int default 384);
alter table emulator_sessions rename to j2me_emulator_instances;
alter table j2me_emulator_instances drop constraint emulator_sessions_owner_id_game_fkey, add foreign key(game) references j2me_game_templates;
create view emulator_sessions with(security_invoker=true) as select * from j2me_emulator_instances;
create table j2me_instance_games(id bigserial primary key,order_id uuid references subscriptions,version uuid references j2me_game_versions,started timestamptz default now());
create table j2me_network_events(id bigserial primary key,order_id uuid not null references subscriptions,version uuid references j2me_game_versions,created timestamptz default now(),result text not null,bytes bigint not null);
create index on j2me_network_events(order_id,created);
do $$ declare n text;begin
 foreach n in array array['j2me_games','j2me_game_versions','j2me_game_files','j2me_game_scans','j2me_game_approvals','j2me_game_templates','j2me_instance_games','j2me_network_profiles','j2me_network_events'] loop
 execute format('alter table %I enable row level security',n);
 end loop;
end $$;
create view j2me_allowed with(security_invoker=true) as
select o.id order_id,o.owner_id,v.id,g.title,g.description,g.category,g.instructions,g.cover,v.version,f.bytes,f.sha256,f.object_key,t.compatibility,p.endpoints,p.kib
from orders o join subscriptions s on s.order_id=o.id join profiles a on a.id=o.owner_id
join j2me_game_templates t on (t.customer is null or t.customer=o.owner_id) and (t.product is null or t.product=o.product) and (t.level is null or t.level=a.level)
join j2me_game_versions v on v.id=t.version join j2me_games g on g.id=v.game
join j2me_game_files f on f.version=v.id and f.kind='jar' join j2me_network_profiles p on p.version=v.id
where v.state='PUBLISHED' and not g.archived and o.status='paid' and o.category='J2ME' and not s.revoked and s.expires>now()
and exists(select from j2me_game_scans c where c.version=v.id and c.passed);
commit;
