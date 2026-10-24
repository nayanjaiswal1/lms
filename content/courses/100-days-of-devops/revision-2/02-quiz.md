---
kind: quiz
id_key: 100-days/revision-2/quiz
course: 100-days-of-devops
section: revision-2
section_title: Revision & Test 2
section_position: 12
title: "Test 2: Services, scheduling, network, SSH, scripting"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "A unit file contains `ExecStart=python app.py`. systemd refuses to start it. What is the likely reason and fix?"
    options:
      - text: "ExecStart needs absolute paths: write /usr/bin/python3 /opt/app/app.py"
        correct: true
      - text: "It must be wrapped in quotes"
      - text: "Restart= must be set first"
      - text: "The unit needs a .sh extension"
    explanation: "systemd does not search PATH or use the working directory of your shell, so the executable must be an absolute path."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A queue worker should be restarted if it crashes, but should stay down when it exits 0 after draining the queue. Which setting?"
    options:
      - text: "Restart=on-failure"
        correct: true
      - text: "Restart=always"
      - text: "Restart=no"
      - text: "RestartSec=0"
    explanation: "on-failure restarts only for non-zero exits, signals and timeouts. always would also restart after a clean exit, and no never restarts."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A script run from your terminal works, but the same command in a crontab does nothing. What do you check first?"
    options:
      - text: "The job's environment: PATH, working directory and absolute paths, plus its redirected log"
        correct: true
      - text: "Whether the monitor is plugged in"
      - text: "Whether the system clock uses UTC"
      - text: "That cron is set to run only on Sundays"
    explanation: "Cron starts jobs with a minimal environment, so tools found through your shell's PATH are often missing. Reproduce with env -i and read the log."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which crontab line runs a job at minute 0 of every second hour on weekdays?"
    options:
      - text: "0 */2 * * 1-5"
        correct: true
      - text: "*/2 0 * * 1-5"
      - text: "0 2 * * 1-5"
      - text: "0 */2 1-5 * *"
    explanation: "Minute 0, hour step 2, any day and month, weekday Monday to Friday. The second option swaps minute and hour and the last puts the weekdays in the day-of-month field."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "From another host, `nc -z -w 3 10.0.0.8 5432` prints nothing for three seconds and then fails. What does that most suggest?"
    options:
      - text: "A firewall or routing problem is dropping the traffic; a closed port would be refused at once"
        correct: true
      - text: "The database is running but has no tables"
      - text: "nc does not support port 5432"
      - text: "The server's DNS name is wrong"
    explanation: "A reachable host with nothing listening replies immediately with a refusal. Silence until the timeout means the packets never got an answer. The command used an IP address, so DNS is not involved."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A deploy script ends with exit status 0 although `tar` failed in `curl -f $URL | tar xz`. Which change fixes the hidden failure?"
    options:
      - text: "set -o pipefail (usually via set -euo pipefail)"
        correct: true
      - text: "Add sleep 1 after the pipeline"
      - text: "Replace the pipe with &"
      - text: "Use echo $? and ignore it"
    explanation: "Without pipefail the pipeline status is the last stage's. pipefail reports the failing stage so set -e can stop the script."
  - id_key: q7
    type: subjective
    difficulty: intermediate
    points: 4
    prompt: >-
      Scenario: you must deploy a small report generator to a new server. A script `gen.sh` must run every night at 01:15 and write to a log, only one copy may ever run at a time,
      and developers must reach the server over SSH with keys only. Using what you learned in days 6 to 10, describe what you would set up: the crontab entry or alternative
      scheduler, how you would make the script safe to run unattended, the SSH settings and files you would use on the server and on a developer's laptop, and how you would test each piece before relying on it.
    multiple: false
    options: []
    explanation: "A strong answer schedules `15 1 * * *` (or a systemd timer with Persistent=true) using absolute paths and a redirected log, wraps the job in flock -n, starts the script with set -euo pipefail and meaningful exit codes, disables PasswordAuthentication and installs developer public keys in authorized_keys, uses ~/.ssh/config entries and an agent on the laptop, and tests with env -i, sshd -t and a real key login."
---
