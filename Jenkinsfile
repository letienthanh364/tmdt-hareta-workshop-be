pipeline {
    agent any

    environment {
        APP_NAME = 'hareta-backend'
        VERSION = 'latest'
    }

    stages {
        stage("Building image") {
            steps {
                withDockerRegistry(credentialsId: 'Dockerhub') {
                    sh 'docker build -t ${APP_NAME}:${VERSION} .' // build docker image
                }
            }
        }
    }
    // when {
    //     expression {
    //         return (env.BRANCH_NAME == 'main')
    //     }
    // }
}