pipeline {
    agent {
        docker {
            args '-u root'
        }
    }

    stages {
        stage('Build') {
            steps {
                script {
                    // Build the Docker image
                    sh "sudo docker build -t hareta ."
                }
            }
        }

        stage('Test') {
            steps {
                // Add your test steps here
                echo 'Running tests...'
            }
        }

        stage('Deploy') {
            steps {
                // Add your deployment steps here
                echo 'Deploying the application...'
            }
        }
    }

    post {
        success {
            echo 'Pipeline succeeded!'
        }
        failure {
            echo 'Pipeline failed. Please check the logs for details.'
        }
        always {
            // This block will be executed regardless of success or failure
            echo 'Cleaning up...'
        }
    }
}