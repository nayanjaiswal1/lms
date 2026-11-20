A software bill of materials (SBOM) lists the components inside what you ship. From `/home/labuser/work/day-91`:

- generate a **CycloneDX** SBOM for the project `app/` with trivy and save it as `sbom.cdx.json`
- scan that SBOM file (not the folder) with trivy for HIGH and CRITICAL vulnerabilities and write the number of findings into `sbom-findings.txt`
- sign the SBOM with your key from the first task, writing `sbom.cdx.json.sig`

Pass `--skip-db-update` to trivy.
