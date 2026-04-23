# Research Summary

## Stack

Build a Go 1.25 CLI with Cobra, `database/sql`, `go-sql-driver/mysql`, `pgx/v5/stdlib`, TOML config, standard JSON output, and a small human table renderer.

## Table Stakes

The v1 product needs named source configuration, deterministic config precedence, metadata inspection, bounded read-only query execution, JSON output, human-readable output, stable errors, and strict credential redaction.

## Architecture

Use a layered CLI: config loading, source resolution, connection factory, dialect adapters, query guard, normalized result model, and renderers. Keep metadata SQL in dialect adapters instead of scattering SQL through command handlers.

## Watch Out For

The main risks are unsafe SQL execution, unstable JSON contracts, credential leakage, and assuming StarRocks metadata behaves exactly like MySQL.

## Source Notes

Research used official Go documentation, driver documentation, StarRocks documentation, and primary project documentation where available.
