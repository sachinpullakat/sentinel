create table if not exists incidents(
 id text primary key, risk int not null, status text not null default 'OPEN');
create table if not exists evidence(
 id bigserial primary key, recorded timestamptz default now(), group_id text not null, body jsonb not null);
create index if not exists timeline on evidence(group_id,id);
alter table evidence add column if not exists event_key text;
create unique index if not exists event_identity on evidence(event_key);
create table if not exists policies(version bigserial primary key, policy text not null, activated timestamptz default now());
create table if not exists agents(run text primary key, seen timestamptz, stats jsonb);
create table if not exists audit(id bigserial primary key, incident text references incidents, changed timestamptz default now(), status text, note text);
