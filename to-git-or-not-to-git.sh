#! bin/bash

GITA_ID=$(curl -X 'GET' \
'https://adam-jerusalem.nd.edu/git/api/v1/users/aabudawo')
echo $GITA_ID