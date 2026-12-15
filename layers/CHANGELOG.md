# Changelog

## 201.0.1 (2026-12-15)

### Maintenance
- **layers**: Benchmark a group send to the in-memory layer

### Performance
- **layers**: Sweep the in-memory layer only when something can expire, and serialize a group message once

## 201.0.0 (2026-12-14)

### Features
- Carry the chanx contract in the major version: v201 is contract 2, API 1, and import paths move from /v2 to /v201

## 2.0.0 (2026-10-26)

### Features
- Version every module with the chanx 2 contract

### Maintenance
- Release each module at its own version

## 0.2.0 (2026-12-15)

### Features
- Move the module path to go.chanx.dev

## 0.1.0 (2026-12-15)

### Documentation
- Add readme, guide and agents guide
- Add testable examples and package overview

### Features
- **layers**: Add channel layer interface, in-memory layer and serializers
