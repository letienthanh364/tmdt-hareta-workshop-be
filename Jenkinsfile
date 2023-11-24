pipeline {
    agent any

    environment {
        APP_NAME = 'hareta'
        VERSION = 'latest'
    }

    stages {
        stage("Removing existing image and running container") {
            when {
                expression {
                    return (env.BRANCH_NAME == 'main')
                }
            }
            steps {
                sh 'docker image rm -f ${APP_NAME}:${VERSION}'
                sh 'docker rm -f ${APP_NAME}'
            }
        }
        stage("Building image") {
            when {
                expression {
                    return (env.BRANCH_NAME == 'main')
                }
            }
            steps {
                sh 'docker build -t ${APP_NAME}:${VERSION} .' // build docker image
            }
        }
        stage("Run the app container") {
            when {
                expression {
                    return (env.BRANCH_NAME == 'main')
                }
            }
            steps {
                sh "chmod +x -R ${env.WORKSPACE}"
                sh './deploy/run.sh'
            }
        }
    }

}