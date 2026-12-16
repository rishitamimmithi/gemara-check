"""
Times AuditLog validation as the number of evidence items grows.

Run it from the root of your gemara checkout (the folder with auditlog.cue):

    python audit_scaling.py

It writes temporary YAML files next to itself and calls `cue vet` on each.
`cue` must be on your PATH. Check with:  cue version

Run it once on main, then once with the guard applied to auditlog.cue,
and compare the two tables.
"""

import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
SIZES = [50, 100, 200]          # number of results; evidence items = 2x this
REPO = os.getcwd()

HEADER = """metadata:
  id: audit-log-scale
  type: AuditLog
  gemara-version: "1.1.0"
  version: "1.0.0"
  description: "scaling probe"
  author:
    id: lead-auditor
    name: "Jane Auditor"
    type: Human
  mapping-references:
    - id: OSPS
      title: "Open Source Project Security Baseline"
      version: "2025.1"
      url: "https://baseline.openssf.org"
    - id: eval-log
      title: "PVTR Evaluation Log"
      version: "2025-08-22"
      url: "https://artifacts.example.com/eval-logs/x.yaml"

target:
  id: gemara-repo
  name: "gemaraproj/gemara"
  type: Software
  uri: "https://github.com/gemaraproj/gemara"
  environment: production
  owner:
    name: "Gemara Maintainers"
    affiliation: "OpenSSF"

stakeholders:
  parties:
    - id: jane-auditor
      name: Jane Auditor
      type: Human
      contact:
        name: "Jane Auditor"
        affiliation: External Audit Firm
  roles:
    - id: auditor
      title: Lead Auditor
    - id: project-lead
      title: Project Lead
  assignments:
    - role-id: auditor
      party-ids: [jane-auditor]
    - role-id: project-lead
      party-ids: [jane-auditor]

owner:
  responsible:
    - auditor
  accountable:
    - project-lead

summary: "scaling probe"

criteria:
  - reference-id: OSPS
    remarks: "baseline"

results:
"""


def build(n_results):
    parts = [HEADER]
    for i in range(n_results):
        parts.append(
            "  - id: AR-{0:05d}\n"
            '    title: "result {0}"\n'
            "    type: Observation\n"
            '    description: "synthetic result {0} for the scaling probe"\n'
            "    criteria-reference:\n"
            "      reference-id: OSPS\n"
            "      entries:\n"
            "        - reference-id: OSPS-AC-01\n"
            "    evidence:\n".format(i)
        )
        for k in range(2):
            parts.append(
                "      - id: EV-{0:05d}-{1}\n"
                "        type: EvaluationLog\n"
                '        description: "synthetic evidence {0}-{1}"\n'
                '        collected-at: "2025-08-22T16:02:00Z"\n'
                "        source:\n"
                "          reference-id: eval-log\n"
                "          entry-id: OSPS-AC-01\n".format(i, k)
            )
    return "".join(parts)


def main():
    if not os.path.exists(os.path.join(REPO, "auditlog.cue")):
        print("Run this from the root of your gemara checkout "
              "(the folder containing auditlog.cue).")
        return 1

    print("{:>8} {:>9} {:>9}  {}".format(
        "results", "evidence", "seconds", "status"))

    for n in SIZES:
        path = os.path.join(HERE, "audit_{}.yaml".format(n))
        with open(path, "w") as fh:
            fh.write(build(n))

        start = time.time()
        proc = subprocess.run(
            ["cue", "vet", "-c", "-d", "#AuditLog", ".", path],
            cwd=REPO, capture_output=True, text=True,
        )
        elapsed = time.time() - start

        if proc.returncode == 0:
            status = "ok"
        else:
            first = (proc.stderr or proc.stdout).splitlines()
            status = "FAIL: " + (first[0][:60] if first else "")

        print("{:>8} {:>9} {:>9.2f}  {}".format(n, n * 2, elapsed, status))
        sys.stdout.flush()

    return 0


if __name__ == "__main__":
    sys.exit(main())
