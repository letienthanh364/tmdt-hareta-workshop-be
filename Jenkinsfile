pipeline {
    agent {
        kubernetes {
            yaml """
                apiVersion: v1
                kind: Pod
                spec:
                  serviceAccountName: jenkins
                  containers:
                  - name: docker
                    image: docker
                    volumeMounts:
                    - name: docker-socket
                      mountPath: /var/run/docker.sock
                    command:
                    - cat
                    tty: true
                  - name: kubectl
                    image: bitnami/kubectl:latest
                    volumeMounts:
                    - name: docker-socket
                      mountPath: /var/run/docker.sock
                    command:
                    - cat
                    tty: true
                  volumes:
                  - name: docker-socket
                    hostPath:
                      path: /var/run/docker.sock
            """
        }
    }

    stages {
        stage("Removing existing image and running container") {
            when {
                expression {
                    return (env.BRANCH_NAME == 'develop')
                }
            }
            steps {
                container('docker') {
                    sh 'docker ps'
                }
            }
        }
    }
}