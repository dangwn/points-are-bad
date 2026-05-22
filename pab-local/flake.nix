{
  description = "Points Are Bad - Local self-hosted API deployment environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        pab-preflight = pkgs.writeShellScriptBin "pab-preflight" ''
          set -euo pipefail
          echo "==> Running preflight checks..."
          errors=0

          # Docker daemon
          if ! command -v docker &>/dev/null; then
            echo "FAIL: docker not found in PATH"
            echo "      Install Docker Desktop: https://www.docker.com/products/docker-desktop/"
            errors=$((errors + 1))
          elif ! docker info &>/dev/null 2>&1; then
            echo "FAIL: Docker daemon is not running"
            echo "      Start Docker Desktop and try again"
            errors=$((errors + 1))
          else
            echo "  OK: Docker daemon running ($(docker --version | cut -d' ' -f3 | tr -d ','))"
          fi

          # Docker Compose v2
          if docker compose version &>/dev/null 2>&1; then
            echo "  OK: Docker Compose $(docker compose version --short)"
          else
            echo "FAIL: 'docker compose' not available (need Compose V2 plugin)"
            errors=$((errors + 1))
          fi

          # .env.production
          SCRIPT_DIR="$(cd "$(dirname "''${BASH_SOURCE[0]}")" && pwd)"
          ENV_FILE="''${PAB_LOCAL_DIR:-.}/.env.production"
          if [[ -f "$ENV_FILE" ]]; then
            echo "  OK: .env.production found"
            rabbit_url=$(grep '^RABBITMQ_URL=' "$ENV_FILE" | cut -d= -f2- || true)
            if [[ -z "$rabbit_url" ]]; then
              echo "FAIL: RabbitMQ env missing (RABBITMQ_URL)"
              errors=$((errors + 1))
            else
              rabbit_url="''${rabbit_url%\"}"
              rabbit_url="''${rabbit_url#\"}"
              rabbit_authority="''${rabbit_url#*://}"
              rabbit_authority="''${rabbit_authority%%/*}"
              rabbit_hostport="''${rabbit_authority#*@}"
              rabbit_host="''${rabbit_hostport%%:*}"
              rabbit_port="''${rabbit_hostport##*:}"
              if [[ -z "$rabbit_host" || "$rabbit_host" == "$rabbit_hostport" ]]; then
                echo "FAIL: Could not parse RabbitMQ host from RABBITMQ_URL"
                errors=$((errors + 1))
              else
                if [[ "$rabbit_port" == "$rabbit_hostport" || -z "$rabbit_port" ]]; then
                  rabbit_port="5672"
                fi
                echo "  OK: RabbitMQ URL configured ($rabbit_host:$rabbit_port)"
                if docker run --rm busybox sh -c "nc -z -w 5 '$rabbit_host' '$rabbit_port'" &>/dev/null; then
                  echo "  OK: RabbitMQ host reachable from a Docker container"
                else
                  echo "FAIL: RabbitMQ host not reachable from a Docker container ($rabbit_host:$rabbit_port)"
                  echo "      Ensure this host/port is reachable from Docker networking before running pab-deploy"
                  errors=$((errors + 1))
                fi
              fi
            fi
            if grep -q "TUNNEL_TOKEN=<paste" "$ENV_FILE" 2>/dev/null; then
              echo "WARN: TUNNEL_TOKEN is not yet configured in .env.production"
            fi
          else
            echo "WARN: .env.production not found at $ENV_FILE"
            echo "      Run 'pab-init-env' to generate one with random secrets"
          fi

          if [[ $errors -gt 0 ]]; then
            echo ""
            echo "FAILED: $errors critical issue(s) found. Fix them before deploying."
            exit 1
          fi

          echo ""
          echo "All preflight checks passed."
        '';

        pab-init-env = pkgs.writeShellScriptBin "pab-init-env" ''
          set -euo pipefail
          ENV_FILE="''${PAB_LOCAL_DIR:-.}/.env.production"

          if [[ -f "$ENV_FILE" ]]; then
            echo "ERROR: $ENV_FILE already exists. Remove it first if you want to regenerate."
            exit 1
          fi

          ACCESS_SECRET=$(${pkgs.openssl}/bin/openssl rand -hex 32)
          REFRESH_SECRET=$(${pkgs.openssl}/bin/openssl rand -hex 32)
          DB_PASSWORD=$(${pkgs.openssl}/bin/openssl rand -hex 16)
          REDIS_PASSWORD=$(${pkgs.openssl}/bin/openssl rand -hex 16)

          cat > "$ENV_FILE" << EOF
          # Cloudflare Tunnel + notifications
          # Tunnel token: Cloudflare Dashboard -> Zero Trust -> Tunnels
          TUNNEL_TOKEN=<paste-your-tunnel-token-here>
          NOTIFICATION_PHONE_NUMBER=

          # API
          API_PORT=8000
          IS_PROD=true

          # Database
          SQL_USERNAME=pab_user
          SQL_PASSWORD=$DB_PASSWORD
          SQL_HOST=postgres
          SQL_PORT=5432
          SQL_DB_NAME=pab_prod

          # Redis
          REDIS_HOST=redis
          REDIS_PORT=6379
          REDIS_PASSWORD=$REDIS_PASSWORD
          REDIS_DB=0
          REDIS_EXP_TIME=7

          # Auth (randomly generated)
          ACCESS_TOKEN_SECRET=$ACCESS_SECRET
          ACCESS_TOKEN_EXPIRE_MINUTES=30
          REFRESH_TOKEN_SECRET=$REFRESH_SECRET
          REFRESH_TOKEN_EXPIRE_DAYS=30

          # CORS / Cookies — update with your actual domains
          FRONTEND_DOMAIN=https://www.pointsarebad.com
          TOP_LEVEL_DOMAIN=.pointsarebad.com
          WEB_HOST_NAME=https://pointsarebad.com
          CORS_ALLOWED_ORIGINS=["https://www.pointsarebad.com"]

          # Points
          NULL_PREDICTION_PENALTY=10
          PREDICTION_CUTOFF_HOURS_BEFORE=4

          # Predict service runtime
          DB_POLL_INTERVAL_SECONDS=300
          MATCH_NOTIFICATION_CRON="0 12 * * *"

          # RabbitMQ transport
          RABBITMQ_URL=amqp://guest:guest@host.docker.internal:5672/
          RABBITMQ_EXCHANGE=whatsapp-io
          RABBITMQ_OUTGOING_QUEUE=outgoing-messages
          RABBITMQ_OUTGOING_ROUTING_KEY=outgoing-messages
          EOF

          # Strip leading whitespace from heredoc indentation
          ${pkgs.gnused}/bin/sed -i 's/^          //' "$ENV_FILE"

          echo "Created $ENV_FILE with random secrets."
          echo ""
          echo "Next steps:"
          echo "  1. Set TUNNEL_TOKEN (from Cloudflare Zero Trust -> Tunnels)"
          echo "  2. Set NOTIFICATION_PHONE_NUMBER to enable match notifications"
          echo "  3. Confirm RabbitMQ settings for Sheep integration"
          echo "  4. Update FRONTEND_DOMAIN / TOP_LEVEL_DOMAIN if your domain differs"
          echo "  5. Run 'pab-deploy' to start the stack"
        '';

        pab-deploy = pkgs.writeShellScriptBin "pab-deploy" ''
          set -euo pipefail
          export PAB_LOCAL_DIR="''${PAB_LOCAL_DIR:-$(pwd)}"
          ENV_FILE="$PAB_LOCAL_DIR/.env.production"
          COMPOSE_FILE="$PAB_LOCAL_DIR/docker-compose.prod.yml"

          # Run preflight
          ${pab-preflight}/bin/pab-preflight

          if [[ ! -f "$ENV_FILE" ]]; then
            echo "ERROR: .env.production not found. Run 'pab-init-env' first."
            exit 1
          fi

          if grep -q "TUNNEL_TOKEN=<paste" "$ENV_FILE"; then
            echo "ERROR: TUNNEL_TOKEN is not configured in .env.production"
            echo "Get your tunnel token from Cloudflare Dashboard -> Zero Trust -> Tunnels"
            exit 1
          fi

          echo ""
          echo "==> Building and starting production stack..."
          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" up --build -d

          echo ""
          echo "==> Waiting for services to be healthy..."
          sleep 3
          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" ps

          echo ""
          echo "==> Checking tunnel connectivity..."
          sleep 5
          if docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" logs cloudflared 2>&1 | grep -q "Registered tunnel connection"; then
            echo "SUCCESS: Tunnel connected to Cloudflare edge"
          else
            echo "WARNING: Tunnel may still be connecting. Check with: pab-logs cloudflared"
          fi

          echo ""
          echo "==> Stack is running."
          echo ""
          echo "Commands: pab-logs, pab-teardown, pab-status"
        '';

        pab-teardown = pkgs.writeShellScriptBin "pab-teardown" ''
          set -euo pipefail
          export PAB_LOCAL_DIR="''${PAB_LOCAL_DIR:-$(pwd)}"
          ENV_FILE="$PAB_LOCAL_DIR/.env.production"
          COMPOSE_FILE="$PAB_LOCAL_DIR/docker-compose.prod.yml"

          echo "==> Stopping production stack..."
          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" down

          echo ""
          echo "Stack stopped. Data volumes preserved."
          echo "To remove volumes: docker compose -f $COMPOSE_FILE --env-file $ENV_FILE down -v"
        '';

        pab-logs = pkgs.writeShellScriptBin "pab-logs" ''
          set -euo pipefail
          export PAB_LOCAL_DIR="''${PAB_LOCAL_DIR:-$(pwd)}"
          ENV_FILE="$PAB_LOCAL_DIR/.env.production"
          COMPOSE_FILE="$PAB_LOCAL_DIR/docker-compose.prod.yml"

          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" logs -f "''${1:-}"
        '';

        pab-status = pkgs.writeShellScriptBin "pab-status" ''
          set -euo pipefail
          export PAB_LOCAL_DIR="''${PAB_LOCAL_DIR:-$(pwd)}"
          ENV_FILE="$PAB_LOCAL_DIR/.env.production"
          COMPOSE_FILE="$PAB_LOCAL_DIR/docker-compose.prod.yml"

          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" ps

          echo ""
          echo "==> Health check:"
          if ${pkgs.curl}/bin/curl -sf http://localhost:8000/healthz >/dev/null 2>&1; then
            echo "  API: healthy (localhost:8000)"
          else
            echo "  API: not responding on localhost:8000"
          fi
        '';

        pab-backup = pkgs.writeShellScriptBin "pab-backup" ''
          set -euo pipefail
          export PAB_LOCAL_DIR="''${PAB_LOCAL_DIR:-$(pwd)}"
          ENV_FILE="$PAB_LOCAL_DIR/.env.production"
          COMPOSE_FILE="$PAB_LOCAL_DIR/docker-compose.prod.yml"

          # Read DB credentials from env file
          SQL_USERNAME=$(grep '^SQL_USERNAME=' "$ENV_FILE" | cut -d= -f2)
          SQL_DB_NAME=$(grep '^SQL_DB_NAME=' "$ENV_FILE" | cut -d= -f2)

          BACKUP_FILE="$PAB_LOCAL_DIR/backups/backup_$(date +%Y%m%d_%H%M%S).sql.gz"
          mkdir -p "$PAB_LOCAL_DIR/backups"

          echo "==> Backing up database..."
          docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" exec -T postgres \
            pg_dump -U "$SQL_USERNAME" "$SQL_DB_NAME" | ${pkgs.gzip}/bin/gzip > "$BACKUP_FILE"

          echo "Backup saved to: $BACKUP_FILE"
        '';

      in {
        devShells.default = pkgs.mkShell {
          packages = [
            pkgs.openssl
            pkgs.curl
            pkgs.awscli2

            pab-preflight
            pab-init-env
            pab-deploy
            pab-teardown
            pab-logs
            pab-status
            pab-backup
          ];

          shellHook = ''
            export PAB_LOCAL_DIR="$(pwd)"

            echo ""
            echo "Points Are Bad — Local Deployment Shell"
            echo "========================================"
            echo ""
            echo "Available commands:"
            echo "  pab-preflight  — Check all prerequisites are met"
            echo "  pab-init-env   — Generate .env.production with random secrets"
            echo "  pab-deploy     — Build and start the full stack"
            echo "  pab-teardown   — Stop the stack (preserves data)"
            echo "  pab-logs       — Tail logs (optionally: pab-logs <service>)"
            echo "  pab-status     — Show container status and health"
            echo "  pab-backup     — Dump PostgreSQL to backups/"
            echo ""

            # Quick Docker check on shell entry
            if ! docker info &>/dev/null 2>&1; then
              echo "WARNING: Docker is not running. Start Docker Desktop before deploying."
              echo ""
            fi
          '';
        };
      });
}
