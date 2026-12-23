select count(*), count(distinct event_key),percentile_disc(array[0.5,0.95,0.99]) within group(order by (body->>'DetectionNS')::bigint),max(recorded)-min(recorded) as span from evidence;
select body->>'Kind',count(*),count(*) filter(where jsonb_typeof(body->'Alerts')='array') alerts from evidence group by 1;
select body->'Workload',count(*) from evidence group by 1;
select risk,status from incidents limit 10;
