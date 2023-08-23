pipeline {
    environment {
        IMAGE_NAME = "toan3082004/hareta"
        IMAGE_TAG = "latest"
        DOCKER_USERNAME = "toan3082004"
        DOCKER_PASSWORD = "toan2004@"
    }
    agent {
        kubernetes {
            yamlFile 'deploy/agent.yaml' 
        }
    }
    stages {
        stage('Build') {
            steps {
                container("docker") {
                    script {
                        sh 'docker build -t ${IMAGE_NAME}:${IMAGE_TAG} .'
                    }
                }
            }
        }
        stage('Pushing image') {
            steps {
                container("docker") {
                    withCredentials([usernamePassword(credentialsId: 'docker hub', usernameVariable: 'USERNAME', passwordVariable: 'PASSWORD')]) {
                        sh 'echo $PASSSWORD | docker login -u $USERNAME --password-stdin'
                        sh 'docker tag toan3082004/hareta toan3082004/hareta'
                        sh 'docker push toan3082004/hareta:latest'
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
                container("kubectl") {
                    withCredentials([file(credentialsId: 'kubernetes-config', variable: 'CONFIG')]) {
                        sh "cp \$CONFIG /.kube/config"
                        sh 'kubectl rollout restart deploy/hareta-backend -n backend'
                    }
                }
            }
        }
    }
}