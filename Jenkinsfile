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
                    return (env.BRANCH_NAME == 'develop')
                }
            }
            steps {
                sh 'echo "toanlecute"'
            }
        }
    }

}