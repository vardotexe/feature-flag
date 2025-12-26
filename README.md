# Feature Flag System

A distributed feature flag system with Change Data Capture (CDC) for real-time cache invalidation.

## Overview

This is a feature flag management system designed to provide:
- Centralized feature flag storage in PostgreSQL
- Real-time cache invalidation using CDC
- High-performance flag evaluation via in-memory cache
- API-driven flag management

### Full System Architecture

![Design](design.png)

### Currently Implemented: CDC Component

This repository currently implements the **CDC (Change Data Capture)** portion of the system:

```
┌─────────────┐         ┌──────────────┐         ┌─────────────┐
│   Writer    │────────▶│  PostgreSQL  │────────▶│  Listener   │
│  (Insert/   │         │   Database   │         │   (CDC)     │
│   Update)   │         │   + Trigger  │         │             │
└─────────────┘         └──────────────┘         └─────────────┘
                              │
                              │ NOTIFY 'events'
                              ▼
                        JSON Payload:
                        {
                          "table": "features",
                          "action": "INSERT|UPDATE|DELETE",
                          "data": {...}
                        }
```

**What's working:**
- PostgreSQL database with feature flags table
- Database trigger that publishes change events via LISTEN/NOTIFY
- Writer application that creates/updates feature flags
- Listener application that receives real-time CDC events

## Quick Start

Follow these steps to run the CDC component:

### Step 1: Start PostgreSQL

```bash
# Start PostgreSQL container
docker-compose up -d

# Verify it's running
docker ps | grep feature-flag-db
```

### Step 2: Run Database Migrations

```bash
# Apply migrations to create tables and triggers
make db_migrate_up
```

This creates:
- `features` table
- Database trigger for CDC events

### Step 3: Run the CDC Listener

Open a terminal and run:

```bash
# Load environment variables
source .envrc

# Start the listener
go run handlers/listener/main.go
```

You should see:
```
Listening for feature flag changes on channel: events
```

### Step 4: Run the Writer (in a new terminal)

Open another terminal and run:

```bash
# Load environment variables
source .envrc

# Start the writer
go run handlers/writer/main.go
```

The writer will:
1. Create a feature flag named "dark-mode"
2. Print the created flag as JSON
3. Update the flag every 10 seconds

### Step 5: Observe CDC Events

Switch back to the listener terminal. You'll see real-time notifications:

```
Received notification - Channel: events, Payload: {"table":"features","action":"INSERT","data":{"id":"...","name":"dark-mode",...}}
Received notification - Channel: events, Payload: {"table":"features","action":"UPDATE","data":{"id":"...","name":"dark-mode",...}}
```