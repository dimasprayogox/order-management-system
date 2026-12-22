
pipeline {
    agent any

    options {
    timestamps()
    disableConcurrentBuilds()
    }

    triggers {
        pollSCM('H/5 * * * *')
    }

    environment {
        PROJECT_DIR = '/home/murkoboy/apps/order-management-system'
        COMPOSE_PROJECT_NAME = 'order-management-system'
        ENV_FILE = 'backend/.env'
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Sync Source') {
            steps {
                sh '''
                    set -eu

                    tar -C "$WORKSPACE" \
                        --exclude='./.git' \
                        --exclude='./.env' \
                        --exclude='./backend/.env' \
                        -cf - . | tar -C "$PROJECT_DIR" -xf -
                '''
            }
        }

        stage('Validate Compose') {
            steps {
                sh '''
                    set -eu
                    cd "$PROJECT_DIR"

                    docker compose \
                        --env-file "$ENV_FILE" \
                        -p "$COMPOSE_PROJECT_NAME" \
                        config --quiet
                '''
            }
        }

        stage('Build') {
            steps {
                sh '''
                    set -eu
                    cd "$PROJECT_DIR"

                    docker compose \
                        --env-file "$ENV_FILE" \
                        -p "$COMPOSE_PROJECT_NAME" \
                        build
                '''
            }
        }

        stage('Deploy') {
            steps {
                sh '''
                    set -eu
                    cd "$PROJECT_DIR"

                    docker compose \
                        --env-file "$ENV_FILE" \
                        -p "$COMPOSE_PROJECT_NAME" \
                        up -d --remove-orphans
                '''
            }
        }

        stage('Verify') {
            steps {
                sh '''
                    set -eu
                    cd "$PROJECT_DIR"

                    docker compose \
                        --env-file "$ENV_FILE" \
                        -p "$COMPOSE_PROJECT_NAME" \
                        ps
                '''
            }
        }
    }
}
