// Comledge CI for the local Jenkins pilot.
// The GitHub Actions workflow stays in place until the equivalent check is
// required by branch protection. This pipeline runs on the dedicated Linux
// agent and performs the same validation as .github/workflows/ci.yml.

pipeline {
  agent { label 'linux-agent-v2' }

  options {
    timeout(time: 45, unit: 'MINUTES')
    disableConcurrentBuilds()
    buildDiscarder(logRotator(numToKeepStr: '30'))
  }

  environment {
    CI = 'true'
  }

  stages {
    stage('Checkout') {
      steps {
        checkout scm
      }
    }

    stage('Install dependencies') {
      steps {
        sh 'pnpm install --frozen-lockfile'
      }
    }

    stage('Validate infrastructure') {
      steps {
        sh '''
          terraform -chdir=infra/bootstrap init -backend=false
          terraform -chdir=infra/bootstrap fmt -check -recursive
          terraform -chdir=infra/bootstrap validate
          terraform -chdir=infra/lightsail init -backend=false
          terraform -chdir=infra/lightsail fmt -check -recursive
          terraform -chdir=infra/lightsail validate
          bash -n infra/lightsail/scripts/bootstrap-instance.sh
          bash -n infra/lightsail/runtime/scripts/deploy-release.sh
          bash -n infra/lightsail/runtime/scripts/restore-postgres.sh
        '''
      }
    }

    stage('Validate workspace') {
      steps {
        sh 'pnpm nx run-many -t lint,typecheck,build,test'
      }
    }

    stage('Infra integration tests') {
      steps {
        sh 'pnpm nx run infra:test-integration'
      }
    }

    stage('API integration tests') {
      steps {
        script {
          env.PG_CONTAINER = sh(
            script: '''printf 'comledge-int-%s' "$(printf '%s:%s' "$JOB_NAME" "$BUILD_NUMBER" | sha256sum | cut -c1-32)"''',
            returnStdout: true
          ).trim()
        }
        sh '''
          set -eu
          : "${PG_CONTAINER:?missing PG_CONTAINER}"
          cleanup() {
            docker rm -f "$PG_CONTAINER" >/dev/null 2>&1 || true
          }
          trap cleanup EXIT
          docker run -d --name "$PG_CONTAINER" \
            --network jenkins-local_default \
            -e POSTGRES_USER=postgres \
            -e POSTGRES_PASSWORD=postgres \
            -e POSTGRES_DB=comledge_test \
            postgres:17 >/dev/null
          ready=0
          for i in $(seq 1 45); do
            if docker exec "$PG_CONTAINER" pg_isready -U postgres -d comledge_test >/dev/null 2>&1; then
              ready=1
              break
            fi
            sleep 2
          done
          test "$ready" -eq 1
          docker exec "$PG_CONTAINER" pg_isready -U postgres -d comledge_test
          export COMLEDGE_TEST_DATABASE_URL="postgres://postgres:postgres@${PG_CONTAINER}:5432/comledge_test?sslmode=disable"
          go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
          "$(go env GOPATH)/bin/migrate" \
            -path apps/api/internal/db/migrations \
            -database "$COMLEDGE_TEST_DATABASE_URL" \
            up
          pnpm nx run api:test-integration
        '''
      }
    }
  }

  post {
    always {
      sh '''
        set -eu
        if [ -n "${PG_CONTAINER:-}" ]; then
          docker rm -f "$PG_CONTAINER" >/dev/null 2>&1 || true
        fi
      '''
      deleteDir()
    }
  }
}
