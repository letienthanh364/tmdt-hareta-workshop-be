pipeline {
    agent {
        kubernetes {
            yaml '''
                apiVersion: v1
                kind: Pod
                spec:
                    dnsConfig:
                        nameservers:
                            - "8.8.8.8"
                    serviceAccountName: jenkins-admin
                    containers:
                        - name: docker
                        image: docker:latest
                        command:
                            - cat
                        tty: true
                        - name: kubectl
                        image: bitnami/kubectl:latest
                        command:
                            - cat
                        tty: true

            '''
        }
    }
    stages {
        stage('Build') {
            steps {
                echo "build"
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