# CLAUDE.md - pab-deploy

## Project Overview

Deployment and infrastructure for "Points Are Bad". Contains CloudFormation templates, Kubernetes manifests, Docker Compose local setup, database schema, and one-off job definitions.

## Tech Stack

- **AWS CloudFormation** -- two stacks: EKS-based (`infra/cfn/`) and ECS-based (`infra/ecs-cfn/`)
- **Kubernetes** (`k8s/`) -- raw kubectl manifests (no Helm)
- **Docker Compose** (`local/`) -- local development (ARM-compatible)
- **Python 3.11** -- one-off jobs (db-migrations, create-admin, create-queues)
- **Alembic** -- database migrations
- **PostgreSQL**, **RabbitMQ**, **Redis**

## Directory Structure

```
pab-deploy/
  infra/
    cfn/               # CloudFormation for EKS (VPC, EKS, EFS, IAM, Fargate, KMS)
    ecs-cfn/           # CloudFormation for ECS (VPC, ECS, RDS, Service Connect, IAM)
      services/        # Per-service ECS task definitions
  jobs/
    create-admin/      # Creates initial admin user via API
    create-queues/     # Creates RabbitMQ queues via management API
    db-migrations/     # Alembic autogenerate + upgrade
  k8s/                 # Kubernetes manifests (namespace, services, jobs, storage)
  local/               # Docker Compose for local dev, deploy scripts
  tables_create.sql    # DDL for users, matches, predictions tables (used by root docker-compose)
```

## Database Schema

Three tables defined in `tables_create.sql`:
- **users** -- user_id (PK), username, email, hashed_password, is_admin, points, correct_scores, largest_error, position
- **matches** -- match_id (PK), match_date, home, away, home_goals, away_goals
- **predictions** -- prediction_id (PK), home_goals, away_goals, user_id (FK), match_id (FK) with CASCADE deletes

An admin seed user (`admin@points-are-bad.com` / `password`) is inserted on init.

## Environment Variables

### Database
`SQL_USERNAME`, `SQL_PASSWORD`, `SQL_HOST`, `SQL_PORT`, `SQL_DB_NAME`

### RabbitMQ
`RABBITMQ_USER`, `RABBITMQ_PASSWORD`, `RABBITMQ_HOST`, `RABBITMQ_PORT`

### Redis
`REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`

### Auth
`ACCESS_TOKEN_SECRET`, `REFRESH_TOKEN_SECRET`, `ACCESS_TOKEN_EXPIRE_MINUTES`, `REFRESH_TOKEN_EXPIRE_DAYS`

### Email
`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_REGION`, `SENDER_EMAIL`, `REDIS_EXP_TIME`, `WEB_HOST_NAME`

### Application
`IS_PROD`, `API_PORT`, `FRONTEND_DOMAIN`, `TOP_LEVEL_DOMAIN`, `NULL_PREDICTION_PENALTY`, `VERIFICATION_QUEUE_NAME`

## Key Conventions

- **Two cloud architectures**: EKS path (`infra/cfn/`) and ECS path (`infra/ecs-cfn/`). ECS is more recent with RDS + Service Connect.
- **Nested CFN stacks**: Both paths use `master.template.yaml` orchestrating child stacks from S3.
- **K8s namespace**: All resources in the `pab` namespace.
- **Init containers**: K8s deployments use `pg_isready` init containers to wait for Postgres.
- **Health checks**: Services expose `/healthz` used by K8s probes and ECS health checks.
- **ConfigMap/Secret split**: Non-sensitive config in ConfigMaps, credentials in Secrets.
