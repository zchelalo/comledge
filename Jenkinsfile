// Comledge CI for the local Jenkins pilot.
// The GitHub Actions workflow stays in place until the equivalent check is
// required by branch protection. This pipeline runs on the dedicated Linux
// agent and performs the same validation as .github/workflows/ci.yml.

pipeline {
  agent { label 'linux' }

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
  }

  post {
    always {
      deleteDir()
    }
  }
}
