APP_NAME=toan3082004/hareta
DEPLOY_CONNECT=root@159.89.206.243

docker rm -f ${APP_NAME}
docker image rm ${APP_NAME}

echo "Docker building..."
GOOS="linux" GOARCH="amd64" go build -o app
docker build -t ${APP_NAME} .
echo "Pushing image to docker hub"
docker tag toan3082004/hareta toan3082004/hareta
docker push toan3082004/hareta:latest

echo "Deploying..."
ssh -o StrictHostKeyChecking=no ${DEPLOY_CONNECT} 'bash -s' < ./deploy/stg.sh

echo "Done"