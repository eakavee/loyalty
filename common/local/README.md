# Running locally with docker compose

All applications can be deployed locally for development with docker-compose files.
We are following a component approach to docker-compose files. You can compose multiple files to get a variety of development environments

## Quick start SSO

### Run SSO stack locally

```bash
# run with custom login page. test@oolio.com/password
docker-compose -f common/local/quickstart.yml --env-file=.env up
```

### How to change the logged in userinfo

Edit the file at `common/docker/data/userinfo.json` to change the userinfo that you see in apps. You can copy paste userinfo from auth0 here.

### Run SSO stack with Auth0 login page

If you run the SSO stack with quickstart-auth0.yml compose file, you can login with Auth0 staging credentials. This means you don't need to edit userinfo.json.
Default login page is recommended for running e2e tests. However use the auth0 method if you want to test your app against a specific user.

```bash
docker-compose -f common/local/quickstart.yml -f common/local/quickstart-auth0.yml
```

### Access example web application

Navigate to [counter.oolio.localhost](http://counter.oolio.localhost) to view the example server side rendered web app.

## Quick start oolio pay

For oolio pay local development with SSO and token validation, you can run quickstart.yml and oolio-pay.yml at the same time.

```bash
docker-compose -f common/docker/quickstart.yml -f common/docker/oolio-pay.yml --envfile=.env up
```

### Access oolio pay merchant dashboard

Navigate to [pay.oolio.localhost](http://pay.oolio.localhost) to access the dashboard

### Test your access token

```bash
# Get a 401
curl -X GET http://localhost:4455/api/whoami -H "Authorization: Bearer invalid-token"

# 200! success
curl -X GET http://localhost:4455/api/whoami -H "Authorization: Bearer <valid-token-from-above-step>"
```

### Run dynamodb locally

```bash
docker-compose -f dynamodb.yml up
```

DynamoDB admin console is available at [http://localhost:8000](http://localhost:8000)

### Run dummy user locally port 4196

```bash
docker-compose -f common/local/dummy-user-login.yml up
```
