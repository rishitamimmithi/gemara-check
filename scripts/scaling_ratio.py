"""Scaling-ratio check for issue #762.

Validates the same kind of document at two sizes and prints how much
slower the larger one is. Run from your gemara folder:

    python scaling_ratio.py

`cue` must be on PATH. Run it once on main, and once on a branch with
fixes-for-762.diff applied, then compare the ratio columns.
"""
import json, os, statistics, subprocess, sys, tempfile, time

TMP = tempfile.gettempdir()


def meta(kind, extra=None):
    m = {"id": "S", "type": kind, "gemara-version": "1.6.0", "version": "1.0.0",
         "description": "scaling probe", "author": {"id": "a", "name": "a", "type": "Human"}}
    if extra:
        m["mapping-references"] = extra
    return m


def guidance(n, see_also):
    gl = []
    for i in range(n):
        g = {"id": f"GL-{i:05d}", "group": f"grp-{i % 5}", "title": f"G{i}",
             "objective": "o", "state": "Active"}
        if see_also:
            g["see-also"] = [f"GL-{(i + k) % n:05d}" for k in (1, 2, 3, 4)]
        gl.append(g)
    return {"metadata": meta("GuidanceCatalog"), "title": "S", "type": "Standard",
            "groups": [{"id": f"grp-{g}", "title": "g", "description": "d"} for g in range(5)],
            "guidelines": gl}


def evaluation(items):
    assessments = items // 2
    refs = [{"id": "OSPS-B", "title": "B", "version": "1", "url": "https://baseline.openssf.org"},
            {"id": "api", "title": "A", "version": "1", "url": "https://docs.github.com"}]
    evals = []
    for c in range(assessments // 10):
        logs = []
        for a in range(10):
            ev = [{"id": f"EV-{c}-{a}-{e}", "type": "api-response",
                   "collected-at": "2026-03-28T04:10:01Z", "description": "d",
                   "source": {"reference-id": "api", "coordinate": "/x",
                              "digest": "sha256:" + "a" * 64}} for e in range(2)]
            logs.append({"requirement": {"reference-id": "OSPS-B", "entry-id": f"R-{c}.{a}"},
                         "description": "d", "result": "Passed", "message": "m",
                         "applicability": ["L1"], "steps": ["s"], "steps-executed": 1,
                         "start": "2026-03-28T04:10:00Z", "end": "2026-03-28T04:10:02Z",
                         "evidence": ev})
        evals.append({"name": f"c{c}", "control": {"reference-id": "OSPS-B", "entry-id": f"C-{c}"},
                      "result": "Passed", "message": "m", "assessment-logs": logs})
    m = meta("EvaluationLog", refs)
    m["author"]["type"] = "Software"
    return {"metadata": m, "result": "Passed",
            "target": {"id": "t", "name": "t", "type": "Software"}, "evaluations": evals}


def audit(items):
    results = []
    for i in range(items // 2):
        results.append({
            "id": f"AR-{i:05d}", "title": f"r{i}", "type": "Observation", "description": "d",
            "criteria-reference": {"reference-id": "OSPS", "entries": [{"reference-id": "OSPS-AC-01"}]},
            "evidence": [{"id": f"EV-{i:05d}-{k}", "type": "EvaluationLog", "description": "d",
                          "collected-at": "2025-08-22T16:02:00Z",
                          "source": {"reference-id": "eval-log", "entry-id": "OSPS-AC-01"}}
                         for k in range(2)]})
    refs = [{"id": "OSPS", "title": "OSPS", "version": "2025.1", "url": "https://baseline.openssf.org"},
            {"id": "eval-log", "title": "E", "version": "1", "url": "https://example.com/x.yaml"}]
    return {"metadata": meta("AuditLog", refs),
            "target": {"id": "t", "name": "t", "type": "Software", "uri": "https://github.com/x/y",
                       "environment": "production", "owner": {"name": "o", "affiliation": "a"}},
            "stakeholders": {
                "parties": [{"id": "p", "name": "P", "type": "Human",
                             "contact": {"name": "P", "affiliation": "A"}}],
                "roles": [{"id": "auditor", "title": "A"}, {"id": "lead", "title": "L"}],
                "assignments": [{"role-id": "auditor", "party-ids": ["p"]},
                                {"role-id": "lead", "party-ids": ["p"]}]},
            "owner": {"responsible": ["auditor"], "accountable": ["lead"]},
            "summary": "s", "criteria": [{"reference-id": "OSPS", "remarks": "r"}],
            "results": results}


def policy(n):
    refs = [{"id": "ISO", "title": "ISO", "version": "2022", "url": "https://www.iso.org/standard/27001"}]
    return {"metadata": meta("Policy", refs), "title": "P",
            "stakeholders": {
                "parties": [{"id": "p", "name": "P", "type": "Human",
                             "contact": {"name": "P", "affiliation": "A"}}],
                "roles": [{"id": "r1", "title": "R1"}, {"id": "r2", "title": "R2"}],
                "assignments": [{"role-id": "r1", "party-ids": ["p"]},
                                {"role-id": "r2", "party-ids": ["p"]}]},
            "contacts": {"responsible": ["r1"], "accountable": ["r2"]},
            "scope": {"in": {"technologies": ["Cloud"]}},
            "imports": {"guidance": [{"reference-id": "ISO"}]},
            "risks": {
                "mitigated": [{"id": f"MIT-{i:05d}",
                               "risk": {"reference-id": "ISO", "entry-id": f"A.{i}"}} for i in range(n)],
                "accepted": [{"id": f"ACC-{i:05d}", "target-id": f"MIT-{i:05d}",
                              "risk": {"reference-id": "ISO", "entry-id": f"A.{i}"},
                              "justification": "x"} for i in range(n)]},
            "adherence": {"non-compliance": "n"}}


# name, definition, builder, smaller size
CASES = [
    ("guidance, no see-also", "#GuidanceCatalog", lambda n: guidance(n, False), 500),
    ("guidance see-also", "#GuidanceCatalog", lambda n: guidance(n, True), 500),
    ("policy accepted-risk", "#Policy", policy, 500),
    ("evaluation evidence", "#EvaluationLog", evaluation, 250),
    ("audit evidence", "#AuditLog", audit, 250),
]


def vet(definition, path):
    start = time.time()
    p = subprocess.run(["cue", "vet", "-c=false", "-d", definition, ".", path],
                       capture_output=True, text=True)
    if p.returncode != 0:
        sys.exit(f"validation failed for {path}:\n{(p.stderr or p.stdout)[:400]}")
    return time.time() - start


def main():
    if not os.path.exists("guidancecatalog.cue"):
        sys.exit("Run this from your gemara folder.")
    print(f"{'case':24} {'sizes':>11} {'small':>8} {'large':>8} {'ratio':>6}  runs")
    for name, definition, build, small in CASES:
        times = {}
        for n in (small, 2 * small):
            path = os.path.join(TMP, f"scale_{definition[1:]}_{n}.json")
            with open(path, "w") as fh:
                json.dump(build(n), fh)
            first = vet(definition, path)
            runs = [first] if first > 20 else [first] + [vet(definition, path) for _ in range(2)]
            times[n] = statistics.median(runs)
        reps = len(runs)
        print(f"{name:24} {small:>5}->{2*small:<5} {times[small]:7.2f}s {times[2*small]:7.2f}s "
              f"{times[2*small]/times[small]:5.2f}x  {reps}", flush=True)


if __name__ == "__main__":
    main()
