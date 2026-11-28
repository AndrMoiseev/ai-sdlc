# Runtime and installation

Install the aisdlc-core skill bundle with its sibling folders, references and schemas. Read the sibling `sdd-shared/api.json` and require API version 2 for the shared document and role contracts. Resolve references, schemas and role instructions relative to that package.

For sdd-setup, sdd-spec, sdd-architect and sdd-apply, make `sdd` available on PATH and run `sdd --help` from the calling environment. For explorer assignments check `sdd explorer validate --help`; for apply also check `sdd apply --help-operation explorer_basis`. Report a missing executable or command before the dependent operation. Supply absolute project, request and output paths. Keep temporary inputs outside the project and skill collections.
