#!/usr/bin/env bash

APP_NAME=hareta


docker rm -f ${APP_NAME}
docker image rm -f ${APP_NAME}
docker load -i ${APP_NAME}.tar
rm -f ${APP_NAME}.tar
docker run -d --name ${APP_NAME} \
    --network my-net \
    -e REDIS__URI="redis://:ngogiahan7203@redis:6379/0" \
    -e MYSQL_GORM_DB_URI="3pxckpkiy51cu3ie4swj:pscale_pw_JxSlv6bnweISuFcZVSa5GfdemEM8Cf0fXgD6VgD2uon@tcp(ap-southeast.connect.psdb.cloud)/mindzone?tls=true&parseTime=true" \
    -e GRPC_USER_CLIENT_URL="kb2a-account:50051"\
    -e AWS_API_KEY="AKIA3RAXFZZ4ESEBKTE5" \
    -e AWS_API_SECRET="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" \
    -e AWS_BUCKET="hareta-bucket" \
    -e AWS_DOMAIN="d2csq352pki9k7.cloudfront.net" \
    -e JWT_SECRET_KEY="giahanismylover" \
    -e MAIL_ADDRESS="smtp.gmail.com:587" \
    -e AWS_REGION="ap-southeast-1" \
    -p 3000:3000 \
    ${APP_NAME}:1.0.0