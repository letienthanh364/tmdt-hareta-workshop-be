pipeline {
    environment {
        DOCKER_REGISTRY = 'docker.io'
		DOCKER_IMAGE_NAME = "toan3082004"
		DOCKER_IMAGE = "harbor.prod.viettq.com/${DOCKER_IMAGE_NAME}"
    }
    agent {
        kubernetes {
            yamlFile 'pod.yaml' 
        }
    }
    stages {
        stage('Build') {
            steps {
                sh 'docker build -t toan3082004/hareta:latest .'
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