
pipeline {
    agent any

    options {
        timestamps()
        disableConcurrentBuilds()
    }

    environment {
        PROJECT_DIR = '/home/murkoboy/apps/order-management-system'
        COMPOSE_PROJECT_NAME = 'order-management-system'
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
                        -cf - . | tar -C "$PROJECT_DIR" -xf -
                '''
            }
        }

        stage('Validate Compose') {
            steps {
                sh '''
                    cd "$PROJECT_DIR"

                    docker compose \
                        -p "$COMPOSE_PROJECT_NAME" \
                        config --quiet
                '''
            }
        }

        stage('Build') {
            steps {
                sh '''
                    cd "$PROJECT_DIR"

                    docker compose \
                        -p "$COMPOSE_PROJECT_NAME" \
                        build
                '''
            }
        }

        stage('Deploy') {
            steps {
                sh '''
                    cd "$PROJECT_DIR"

                    docker compose \
                        -p "$COMPOSE_PROJECT_NAME" \
                        up -d --remove-orphans
                '''
            }
        }

        stage('Verify') {
            steps {
                sh '''
                    cd "$PROJECT_DIR"

                    docker compose \
                        -p "$COMPOSE_PROJECT_NAME" \
                        ps
                '''
            }
        }
    }
}

