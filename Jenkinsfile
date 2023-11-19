pipeline {
    agent any

    stages {
        stage('Build') {
            steps {
                docker build -t hareta .
                // Add your build steps here
                echo 'Building the application...'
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