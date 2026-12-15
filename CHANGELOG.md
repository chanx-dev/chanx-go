# Changelog

## 201.0.1 (2026-12-15)

### Maintenance
- Bump the Pages actions to the releases that deploy

### Performance
- Parse, validate and encode plain frames directly, and reuse a connection's frame goroutines

## 201.0.0 (2026-12-14)

### Features
- Carry the chanx contract in the major version: v201 is contract 2, API 1, and import paths move from /v2 to /v201

## 2.3.1 (2026-12-15)

### Bug fixes
- Validate one handler as a union discriminated by action, and refuse a null version

### Documentation
- List chanx-rs, the Rust implementation

### Maintenance
- Bump golang.org/x/net to v0.64.0 for GO-2026-7051 and GO-2026-7052
- **docs**: Publish the audit event before the broadcast, so the spy test cannot look too early

## 2.3.0 (2026-11-11)

### Features
- Ordered topics keep their frames in arrival order

## 2.2.0 (2026-11-10)

### Bug fixes
- Let a Go type keep a name a hook's $defs claimed first

### Features
- Lift the $defs a schema hook supplies into the document

## 2.1.0 (2026-11-03)

### Features
- Send errors as RFC 9457 problem details
- List the error payload schemas in AsyncAPI documents
- Read error payloads as problems in clients and hooks

### Maintenance
- Handle TestReceiveHelpers frames in order

## 2.0.1 (2026-10-27)

### Bug fixes
- Require Replies on a handler returning chanx.Message

### Documentation
- Point CONTRIBUTING at the docs site, not a module path
- Declare what a handler sends with Replies, keep Emits for the rest
- Map every struct consumer part to its function-style form

### Maintenance
- Wait before asking the Go proxy for a new tag, and retry
- Check the site keeps the go-import tag before deploying

## 2.0.0 (2026-10-26)

### Features
- Version every module with the chanx 2 contract

### Maintenance
- Release each module at its own version
- Tag releases once CI passes on the release commit
- Let make release run ahead of origin/main

## 0.2.0 (2026-10-26)

### Documentation
- Add the chanx-go logo, family colours, social card and a demo video
- Lead the README with the logo and demo, and cover the Go client
- Rewrite the README around a runnable quick start and typed clients
- Check errors in the README's Go client example
- Add Dial and Generate examples, and cover mounting and clients in doc.go

### Features
- Move the module path to go.chanx.dev

### Maintenance
- Push the root release tag on its own
- Run the humanizer and diataxis checks in the docs skill

## 0.1.0 (2026-10-26)

### Documentation
- Add readme, guide and agents guide
- Add contributing guide
- Add testable examples and package overview
- Add documentation site
- Add Go client guide

### Features
- **protocol**: Add wire protocol helpers
- Add message schema inference and validation
- **transport**: Add connection interface and websocket transports
- Add consumers, topics and engine
- **chanxtest**: Add test client and layer spy
- **nethttp**: Add net/http adapter
- **asyncapi**: Add AsyncAPI 3.0 generator
- Add auth helpers and delta tracker
- **client**: Add Go client for chanx servers
- **codegen**: Generate typed Go clients from AsyncAPI documents

### Maintenance
- Initialize chanx-go project
- Add workflows and release script
- Compute release version from commit history
- Test each module alone on the latest go patch
- **examples**: Require go 1.26 for patched dependencies
- Run govulncheck on the latest go only
- Add docs writing skill
