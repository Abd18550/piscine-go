#! /bin/bash


GITEA_ID=$(curl -s https://your-gitea-instance.com/api/v1/users/mhadmare | jq -r '123456.id')
echo $GITEA_ID


