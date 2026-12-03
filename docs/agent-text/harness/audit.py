#!/usr/bin/env python3
"""audit.py <id>...: which instruction files each replicate opened, which
skills it invoked, and any read outside its own tree. Reads the run's
stream-json and its stored transcript; never the candidate's own claims."""
import json, re, sys
from pathlib import Path

TEXT = re.compile(r"(?:[\w./-]*/)?[\w.-]+\.md\b|\.claude/rules[\w./-]*|SKILL\.md")
ALLOWED = ("/work", "/usr", "/root/go", "/root/.cache", "/opt", "/nix", "/proc", "/dev", "/etc", "/bin", "/tmp", "/root/.bun", "/root/.ccr", "/lib")
ABS = re.compile(r"(?<![\w.~-])/(?:[A-Za-z0-9_.-]+/?)+")

def events(rid):
    for l in open(f"/srv/out/{rid}/stream.jsonl"):
        try:
            yield json.loads(l)
        except ValueError:
            pass

report = {}
for rid in sys.argv[1:]:
    opened, skills, outside, autoload, tools = set(), set(), set(), set(), 0
    for d in events(rid):
        if d.get("type") == "assistant":
            for c in d["message"].get("content", []):
                if c.get("type") != "tool_use":
                    continue
                tools += 1
                inp = json.dumps(c.get("input", {}))
                if c["name"] == "Skill":
                    skills.add(c["input"].get("skill", "?"))
                for m in TEXT.findall(inp):
                    opened.add(m.replace("/work/SlipStream/", ""))
                for m in ABS.findall(inp):
                    if not m.startswith(ALLOWED) and len(m) > 2:
                        outside.add(m)
        if d.get("type") == "user":
            s = json.dumps(d)
            for m in re.findall(r"Contents of (/work/SlipStream/[^\s\"]+)", s):
                autoload.add(m.replace("/work/SlipStream/", ""))
    for t in Path(f"/srv/out/{rid}/transcripts").rglob("*.jsonl") if Path(f"/srv/out/{rid}/transcripts").exists() else []:
        s = t.read_text()
        for m in re.findall(r"Contents of (/work/SlipStream/[^\s\"\\]+)", s):
            autoload.add(m.replace("/work/SlipStream/", ""))
    meta = Path(f"/srv/out/{rid}.meta").read_text().split()
    run = Path(f"/srv/out/{rid}/run.txt").read_text().strip()
    cost = next((d.get("total_cost_usd") for d in events(rid) if d.get("type") == "result"), None)
    report[rid] = {"cond": meta[0], "task": meta[1], "run": run, "cost": cost, "tool_calls": tools,
                   "opened_text": sorted(opened), "skills": sorted(skills), "autoloaded": sorted(autoload), "outside": sorted(outside)}
json.dump(report, sys.stdout, indent=1)
