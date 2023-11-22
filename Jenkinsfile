pipeline {
    agent any

    environment {
        APP_NAME = 'hareta-backend'
        VERSION = 'latest'
    }

    stages {
        stage("Removing existing image and running container") {
            steps {
                sh 'docker image rm -f ${APP_NAME}:${VERSION}'
                sh 'docker rm -f ${APP_NAME}'
            }
        }
        stage("Building image") {
            steps {
                sh 'docker build -t ${APP_NAME}:${VERSION} .' // build docker image
            }
        }
        stage("Run the app container") {
            steps {
                sh './deploy/run.sh'
            }
        }
    }
    // when {
    //     expression {
    //         return (env.BRANCH_NAME == 'main')
    //     }
    // }
}