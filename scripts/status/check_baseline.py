"""Checks that the dates of the status page are the dates of the plan.

The stage dates live in scripts/status/config.toml; the same dates are in the milestone table of docs/pm/schedule.md
(section 1). A date that changes in one place and not in the other would make the page lie, so the docs workflow runs
this check on every pull request that touches either file.

Run it by hand:  python3 scripts/status/check_baseline.py
"""
import pathlib
import re
import sys
import tomllib

ROOT = pathlib.Path(__file__).resolve().parents[2]
ISO_IN_BRACKETS = re.compile(r"\((\d{4}-\d{2}-\d{2})\)")


def milestone_section(text: str) -> str:
    """Section 1 of schedule.md, the milestone table (from its heading to the next heading)."""
    lines, section, inside = text.splitlines(), [], False
    for line in lines:
        if line.startswith("## "):
            if inside:
                break
            inside = line.startswith("## ۱.")
        elif inside:
            section.append(line)
    return "\n".join(section)


def schedule_dates(text: str) -> dict:
    """{"M1": "2027-01-09", ..., "commitment": "2027-04-05"} read from the milestone table."""
    found = {}
    for line in milestone_section(text).splitlines():
        iso = ISO_IN_BRACKETS.search(line)
        if not iso or not line.startswith("|"):
            continue
        code = re.match(r"^\|\s*`(M\d)`\s*\|", line)
        if code:
            found[code.group(1)] = iso.group(1)
        elif "تعهد" in line:
            found["commitment"] = iso.group(1)
    return found


def compare(cfg: dict, doc: dict) -> list:
    """What differs between the config and the schedule table (an empty list means they agree)."""
    wanted = {f"M{s['n']}": s["due"] for s in cfg["stages"] if s["n"] >= 1}
    wanted["commitment"] = cfg["baseline"]["commitment"]
    problems = []
    for code, date in wanted.items():
        if code not in doc:
            problems.append(f"{code} is in config.toml but not in the milestone table of docs/pm/schedule.md")
        elif doc[code] != date:
            problems.append(f"{code}: config.toml says {date}, docs/pm/schedule.md says {doc[code]}")
    for code in doc:
        if code not in wanted:
            problems.append(f"{code} is in the milestone table of docs/pm/schedule.md but not in config.toml")
    return problems


def main() -> int:
    cfg = tomllib.loads((ROOT / "scripts" / "status" / "config.toml").read_text(encoding="utf-8"))
    doc = schedule_dates((ROOT / "docs" / "pm" / "schedule.md").read_text(encoding="utf-8"))
    problems = compare(cfg, doc)
    for problem in problems:
        print(f"ERROR: {problem}")
    if problems:
        print("A stage date changes only through a change request (docs/pm/change-control.md). "
              "Change it in scripts/status/config.toml and docs/pm/schedule.md in the same pull request.")
        return 1
    print(f"OK: the {len(doc)} dates of the status page match the milestone table of docs/pm/schedule.md.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
