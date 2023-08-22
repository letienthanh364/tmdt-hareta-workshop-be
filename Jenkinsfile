pipeline {
    environment {
        IMAGE_NAME = "toan3082004/hareta"
        IMAGE_TAG = "latest"
    }
    agent {
        kubernetes {
            yamlFile 'pod.yaml' 
        }
    }
    stages {
        stage('Build') {
            steps {
                echo "build"
                container("docker") {
                    script {
                        sh 'docker build --network=host -t ${IMAGE_NAME}:{IMAGE_TAG} .'
                    }
                }
            }
        }
        stage('Test') {
            steps {
                echo 'Testing..'
            }
        }
        stage('Deploy') {
            steps {
                echo 'Deploying....'
            }
        }
    }
}