# CLAUDE.md - pab-deploy

## Project Overview

Deployment and infrastructure repository for "Points Are Bad" (PAB), a score-prediction web application where users predict football match scores and are ranked on a leaderboard. This repo contains all infrastructure-as-code, Kubernetes manifests, Docker Swarm local setup, and one-off job definitions needed to provision and run the application.

## Tech Stack / Tools

- **AWS CloudFormation** -- two separate stacks:
  - `infra/cfn/` -- EKS-based deployment (VPC, EKS cluster, EFS, Fargate, KMS, IAM, admin jump host)
  - `infra/ecs-cfn/` -- ECS-based deployment (VPC, ECS cluster, RDS Postgres, Service Connect, security groups, IAM, per-service task definitions)
- **Kubernetes** (`k8s/`) -- raw kubectl manifests (no Helm, though commented-out Helm template placeholders exist)
- **Docker / Docker Swarm** (`local/`) -- local development via `docker-compose-arm.yml` and Docker Swarm overlay network
- **Python 3.11** -- one-off jobs (db-migrations, create-admin, create-queues) packaged as Docker images
- **Alembic** -- database migration tool (autogenerate + upgrade)
- **PostgreSQL** (10.17 locally, RDS in AWS)
- **RabbitMQ** (3-management) -- message broker
- **Redis** -- caching / session store
- **Nginx** -- reverse proxy / API gateway in K8s

## Directory Structure

```
pab-deploy/
  infra/
    cfn/               # CloudFormation templates for EKS-based infra
      master.template.yaml   # Nested stack root (VPC, EKS, EFS, IAM, Fargate, KMS, admin host)
    ecs-cfn/           # CloudFormation templates for ECS-based infra
      master.template.yaml   # Nested stack root (VPC, ECS cluster, RDS, IAM, security groups, services)
      services/        # Per-service ECS task definitions (adminer, auth-server, email-server, mailbox, pab-server, rabbitmq, redis)
      generic/         # Reusable template (service_without_lb)
    lambda-artifacts/  # Zipped Lambda code for EKS ConfigMap management
  jobs/
    create-admin/      # Python job: creates initial admin user via auth-server API
    create-queues/     # Python job: creates RabbitMQ queues via management API
    db-migrations/     # Python job: runs Alembic autogenerate + upgrade against Postgres
  k8s/
    namespace/         # Namespace definition (pab)
    postgres/          # Postgres deployment with EFS-backed PV (cloud)
    postgres-local/    # Postgres deployment with local PV
    redis/             # Redis deployment
    rabbitmq/          # RabbitMQ deployment
    adminer/           # Adminer (DB admin UI) deployment
    nginx/             # Nginx reverse proxy (routes /api -> mailbox, /rabbitmq, /adminer)
    services/          # Application microservices (auth-server, email-server, mailbox, pab-server)
    jobs/              # K8s Job manifests for create-admin-user, create-rmq-queues, db-migrations
    storage/           # EFS CSI driver StorageClass
    deploy.sh          # Ordered kubectl apply script
    teardown.sh        # Deletes namespace + PV + local data
  local/
    docker-compose-arm.yml  # Docker Compose for local dev (ARM/Apple Silicon)
    deploy.sh               # Local deploy: swarm init, stack deploy, run migrations
    scripts/                # Kafka cluster ID helper scripts (commented out Kafka setup)
  tables_create.sql    # Reference DDL for users, matches, predictions tables
```

## Application Services (Microservices)

| Service | Port | Purpose |
|---|---|---|
| **mailbox** | 9000 | WebSocket/API gateway; routes requests to auth-server and pab-server |
| **auth-server** | 9001 | Authentication (JWT access/refresh tokens, user creation) |
| **email-server** | 9002 | Email sending via AWS SES, email verification with Redis-backed tokens |
| **pab-server** | 9003 | Core game logic (matches, predictions, scoring) |

All service images are published under the `pointsarebad/` Docker Hub namespace.

## Deployment Process

### Local (Docker Swarm)
```bash
# From repo root:
./local/deploy.sh
# This: leaves any existing swarm, prunes containers, inits swarm,
# creates overlay network, deploys stack, then runs db-migrations container.
```

### Kubernetes (EKS)
```bash
cd k8s
./deploy.sh
# Applies manifests in order:
# 1. Namespace
# 2. Data stores (postgres, adminer, redis, rabbitmq)
# 3. Jobs (db-migrations, create-rmq-queues)
# 4. App services (email-server, auth-server, pab-server, mailbox)
# 5. Nginx reverse proxy
# 6. Create admin user job
```

### AWS CloudFormation
- **EKS path**: Deploy `infra/cfn/master.template.yaml` as a nested stack. Templates must be uploaded to S3 (`pab-deploy-templates` bucket, `eu-west-1`).
- **ECS path**: Deploy `infra/ecs-cfn/master.template.yaml`. Uses ECS Service Connect for inter-service discovery, RDS for Postgres, and ALBs for public-facing services (mailbox, adminer, rabbitmq management).

## Environment Variables

### Database (used by auth-server, pab-server, db-migrations job)
- `SQL_USERNAME` / `DB_USER` -- Postgres username
- `SQL_PASSWORD` / `DB_PASSWORD` -- Postgres password
- `SQL_HOST` / `DB_HOST` -- Postgres hostname
- `SQL_PORT` / `DB_PORT` -- Postgres port (default 5432)
- `SQL_DB` / `DB_NAME` -- Database name
- `DB_TYPE` -- SQLAlchemy dialect (default `postgresql+psycopg2`)

### RabbitMQ
- `RABBITMQ_USER` / `RABBITMQ_USERNAME` -- RabbitMQ user (default `guest`)
- `RABBITMQ_PASSWORD` -- RabbitMQ password
- `RABBITMQ_HOST` -- RabbitMQ hostname
- `RABBITMQ_PORT` -- AMQP port (5672) or management API port (15672 for queue creation job)
- `QUEUES` -- Comma-separated queue names (default `email-verify,heartbeat`)

### Redis
- `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`

### Auth / Tokens
- `ACCESS_TOKEN_SECRET`, `REFRESH_TOKEN_SECRET`
- `ACCESS_TOKEN_EXPIRE_MINUTES`, `REFRESH_TOKEN_EXPIRE_DAYS`

### Email
- `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_REGION`
- `SENDER_EMAIL` -- From address (default `no-reply@pointsarebad.com`)
- `REDIS_EXP_TIME` -- Verification token TTL in days
- `WEB_HOST_NAME` -- Frontend URL for verification links

### Application
- `IS_PROD` -- Toggle production mode (`"true"/"false"` or `0/1`)
- `FRONTEND_DOMAIN` -- CORS origin for mailbox
- `NULL_PREDICTION_PENALTY` -- Points penalty for missing predictions (default 10)
- `AUTH_SERVER_HOST`, `AUTH_SERVER_PORT`, `PAB_SERVER_HOST`, `PAB_SERVER_PORT` -- Internal service routing in mailbox

### Admin User Creation Job
- `AUTH_SERVER_URL` -- Full URL to auth-server (default `http://auth-server:9001`)
- `USERNAME`, `EMAIL`, `PASSWORD` -- Admin account credentials

## Key Conventions and Patterns

- **Two parallel cloud architectures**: The repo contains both an EKS path (`infra/cfn/`) and an ECS path (`infra/ecs-cfn/`). The ECS path appears more recent and includes RDS + Service Connect.
- **Nested CloudFormation stacks**: Both CFN paths use a `master.template.yaml` that orchestrates child stacks. Templates are stored in S3 and referenced by URL.
- **K8s namespace isolation**: All resources deploy into the `pab` namespace.
- **Init containers**: K8s deployments use Postgres `pg_isready` init containers to wait for database availability before starting.
- **Health checks**: Services expose `/healthz` endpoints used by both K8s probes (readiness + liveness) and ECS health checks.
- **ConfigMap + Secret separation**: K8s config is split into ConfigMaps (non-sensitive: hostnames, ports, flags) and Secrets (sensitive: passwords, tokens). Secrets in the repo contain base64-encoded placeholder values.
- **Docker images target linux/amd64**: All Dockerfiles use `--platform=linux/amd64`.
- **Commented-out Helm references**: K8s manifests contain commented-out Helm template syntax, suggesting a future or abandoned migration to Helm charts.
- **Commented-out Kafka**: The docker-compose file has extensive commented-out Kafka/Schema Registry/Kafka Connect configuration, indicating planned but unused event streaming.
- **Alembic autogenerate**: The db-migrations job stamps head, autogenerates a revision from SQLAlchemy models, then upgrades -- designed to be idempotent on each deploy.
