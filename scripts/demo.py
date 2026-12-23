"""Build an offline-only page from the reviewed, single-case lab capture."""
import json
from pathlib import Path
import re

raw = Path("evidence/integration.log").read_text(encoding="utf8").strip()
sets = []
while raw:
    value, n = json.JSONDecoder().raw_decode(raw)
    sets.append(value)
    raw = raw[n:].strip()

events, _, history, cases = sets
if len(cases) != 1 or len(events) != 4 or len(history)!=1:
    raise ValueError("Review new dataset before publishing")
rows = []
for record in events:
    body = record["body"]
    if body["Comm"] != "sentinel-lab" or body["Source"] != "recorded" or body["Group"] != cases[0]["id"]:
        raise ValueError("Unexpected source")
    keep = "NS PID Parent Start ParentStart Group Cgroup UID GID Kind Comm Ancestors Risk Source".split()
    row = {k:body[k] for k in keep}
    row["Alerts"] = []
    for rule in body["Alerts"] or []:
        if rule["ID"] not in ("launch","burst","lifecycle"):
            raise ValueError("Unexpected rule")
        row["Alerts"].append({k:rule[k] for k in ("ID","Severity","Advice")})
    rows.append(row)
if history[0]["note"] != "lab":
    raise ValueError("Never export investigator notes")
payload = json.dumps([rows,cases,history]).replace("<",r"\u003c")
source = Path("index.html").read_text(encoding="utf8")
page = source.split("async function policyEditor",1)[0]
page = re.sub(r"<form id=login>.*?</form>|<details id=policy.*?</details>","",page,flags=re.S)
page = page.replace("INVESTIGATION · READ ONLY","RECORDED · READ ONLY")
page = page.replace("Enter a reader token to load up to 200 recent records.","Recorded Docker Desktop / WSL2 lab · Newest events first")
page += ";[rows,cases,historyRows]=" + payload + ";render()</script></html>"
if any(x in page for x in ("fetch(", "/v1/", "password", "Bearer ")):
    raise ValueError("Network controls present in recorded page")
page = page.replace("RECORDED · READ ONLY","Recorded Interactive Demonstration")
page = page.replace("Recorded Docker Desktop / WSL2 lab · Newest events first","Explore a genuine Linux process trace recorded locally with eBPF. This replay uses pseudonymous process IDs and relative timestamps. Expand the incident or a row to inspect the evidence.")
page = page.replace("</header>",'<nav><a href="#proof">Benchmarks</a><a href="https://github.com/sachinpullakat/sentinel">GitHub ↗</a></nav></header>')
page = page.replace("</main>","</main>"+Path("scripts/recorded.html").read_text(encoding="utf8"))
for dest in (Path("demo.html"), Path("public-demo/index.html")):
    dest.parent.mkdir(exist_ok=True)
    dest.write_text(page,encoding="utf8",newline="\n")
