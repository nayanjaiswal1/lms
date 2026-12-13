---
kind: lesson
stable_key: 100-days/day-94/lesson
course: 100-days-of-devops
section: day-94-chaos-recovery
section_title: 'Day 94: Chaos and recovery'
section_position: 112
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 94: Kill things on purpose and prove they come back'
estimated_minutes: 50
source:
  - original
---

Production breaks. Disks fill, processes get OOM-killed, nodes disappear. A system that has never been broken on purpose only has a theory about how it recovers. Today you build the smallest versions of the three things that make recovery real: something that restarts what died, an experiment that proves it, and redundancy so users do not notice. Work in `/home/labuser/work/day-94/`.

## Supervision: restart, back off, give up

A supervisor owns a child process. When the child exits it starts a new one. Three rules separate a good supervisor from a loop: **delay** between restarts so a failing process does not burn the CPU, a **limit** so an unfixable crash is reported (a crash loop that restarts forever hides the bug), and **signal forwarding** so that stopping the supervisor also stops the child.

```bash
"$@" & child=$!        # start in the background so the shell can react to signals
wait "$child"          # a trap runs while we wait here
trap 'kill -TERM "$child"; wait "$child"; exit 0' TERM INT
```

systemd (`Restart=on-failure`, `RestartSec=`, `StartLimitBurst=`), the Kubernetes kubelet (`restartPolicy`, `CrashLoopBackOff`) and supervisord implement exactly this. Which restart policy is right depends on the workload: a web server should always come back, a one-shot job should only restart on failure.

[[lab-task:1]]

## Chaos experiments

Chaos engineering is the habit of breaking things deliberately, in a controlled way, to learn how they fail. An experiment has four parts: a **steady state** (what "healthy" means in a number or a check), a **hypothesis** ("if I kill the worker, a new one is running within a second"), an **action** (kill it), and a **measurement** (how long did recovery really take). Keep the **blast radius** small: start with one process in a lab, then one instance in staging, and only then production, with a way to stop the experiment.

```bash
old=$(tail -n1 worker.pids); kill -9 "$old"
# measure how long until tail -n1 worker.pids differs from $old
```

An experiment must be able to fail. If your script prints success even when nothing restarts, it is a decoration. Record the numbers: recovery time is a reliability metric like any other and it should be compared run to run.

[[lab-task:2]]

## Redundancy and failover

A single instance, even supervised, has a gap while it restarts: requests in that window fail. With two replicas and a client (or a load balancer with health checks) that tries the other one when the first does not answer, one failure is invisible to users. The supervisor then restores the lost replica in the background so the system is back to full redundancy before the next failure.

```bash
curl -sf --max-time 0.5 http://127.0.0.1:18941/ || curl -sf --max-time 0.5 http://127.0.0.1:18942/
```

Redundancy has its own traps: two replicas in the same failure domain (same host, same zone) fail together, and a failover that was never exercised often does not work. That is why you test it by killing one.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d94-q1", "type": "mcq",
    "prompt": "A service crashes immediately at start because of a bad configuration value. Why should a supervisor stop restarting it after a limit?",
    "options": [
      {"id": "a", "text": "Restarting cannot fix a deterministic crash, so a limit turns an endless loop into a visible failure that someone must fix"},
      {"id": "b", "text": "Because processes can only be started five times"},
      {"id": "c", "text": "To save disk space used by pid files"},
      {"id": "d", "text": "Supervisors are not allowed to restart anything"}
    ],
    "correct": "a",
    "explanation": "A restart helps against transient failures. For a crash that happens every time, endless restarts only hide the problem and waste resources; reporting it (CrashLoopBackOff, a failed unit) is the useful behaviour." },
  { "id": "d94-q2", "type": "mcq",
    "prompt": "Which statement describes a good chaos experiment?",
    "options": [
      {"id": "a", "text": "It states a steady state and a hypothesis, changes one thing with a small blast radius, and measures the result"},
      {"id": "b", "text": "It kills random production servers at peak traffic to see what happens"},
      {"id": "c", "text": "It is run once and never repeated"},
      {"id": "d", "text": "It only succeeds, so that dashboards stay green"}
    ],
    "correct": "a",
    "explanation": "The value is in the controlled learning: a hypothesis you can falsify, a limited blast radius, and a measured outcome you can compare next time." }
] }
```
