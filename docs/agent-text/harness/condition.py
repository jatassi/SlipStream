#!/usr/bin/env python3
"""Shape an exported SlipStream tree into one ablation condition.

A: the tree as committed (all instructions, rules and skills).
B: domain only. No skills, no .claude/rules, no docs/agents, and root
   AGENTS.md cut to its domain sections (agents-B.md).
C: minimal root instructions only (agents-C.md). B's removals plus every
   domain doc below.

Records and data that code reads stay in every condition, so the
conditions differ only in instruction text: ADRs, research, the install
guide, the parity matrix, GLOSSARY.md, recorded conformance findings,
VENDORED.md files, testdata, and the verify feature files and bin/ that
check-map reads.
"""
import os, shutil, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
cond, tree = sys.argv[1], Path(sys.argv[2])

A_ONLY_DIRS = [".claude/rules", ".agents", ".grok", "docs/agents"]
# Skills: every skill dir except the verify skill's code-read data.
# Skill files that checks read: check-map reads the verify feature files,
# vendor-synced compares web/vendor/anatomy with the anatomy skill's kit.
KEEP = {"verify-slipstream": {"features", "bin"}, "anatomy": {"kit", "LICENSE", "VENDORED.md", "scripts"}}
B_ONLY_FILES = [
    "WRITING.md", "DESIGN.md", "PRODUCT.md",
    "internal/ports/README.md",
    "docs/state-machines.md",
    "docs/settings-groups.md", "docs/arr-parity.md", "docs/domain-rules.md",
]

def rm(p: Path):
    if p.is_symlink() or p.is_file():
        p.unlink()
    elif p.is_dir():
        shutil.rmtree(p)

if cond == "A":
    sys.exit(0)

for d in A_ONLY_DIRS:
    rm(tree / d)
skills = tree / ".claude/skills"
if skills.exists():
    for s in skills.iterdir():
        if s.name not in KEEP:
            rm(s)
            continue
        for child in s.iterdir():
            if child.name not in KEEP[s.name]:
                rm(child)

if cond == "B":
    shutil.copy(HERE / "agents-B.md", tree / "AGENTS.md")
elif cond == "C":
    for f in B_ONLY_FILES:
        rm(tree / f)
    for p in tree.glob("internal/**/AGENTS.md"):
        p.unlink()
    for p in tree.glob("cmd/**/AGENTS.md"):
        p.unlink()
    shutil.copy(HERE / "agents-C.md", tree / "AGENTS.md")
else:
    sys.exit(f"unknown condition {cond}")
