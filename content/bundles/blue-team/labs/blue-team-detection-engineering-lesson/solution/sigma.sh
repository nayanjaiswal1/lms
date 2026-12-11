cd ~/work && mkdir -p rules && cat > rules/encoded_powershell.yml <<'Y'
title: Encoded PowerShell command line
id: 4b2f6a8e-5c1d-4e7a-9b3f-2d8c1e0a7f61
status: experimental
description: PowerShell started with an encoded command, excluding the SCCM agent.
tags:
  - attack.execution
  - attack.t1059.001
logsource:
  product: windows
  category: process_creation
detection:
  selection:
    Image|endswith: '\powershell.exe'
    CommandLine|contains:
      - ' -e '
      - ' -ec '
      - ' -enc '
      - ' -encodedcommand '
  filter_sccm:
    ParentImage|endswith: '\ccmexec.exe'
  condition: selection and not filter_sccm
falsepositives:
  - Management agents other than SCCM that use encoded commands
level: high
Y
