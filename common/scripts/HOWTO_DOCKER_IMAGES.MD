# How to build and push docker images

## Case 1: Build and push single app

### Step 1: Build image

```sh
# Make sure yarn install and build has been done
yarn install
yarn build

# Configure github token
export GITHUB_TOKEN="personal access token with packages read permission"

# Build iamges for payfac merchant service
yarn turbo run docker-build --scope="@oolio/payfac-merchant-service"
```

### Step 2: Push images

```
# Assuming tag name is 0.1.2 as per payfac-merchant-service/package.json
./common/scripts/736923576672.dkr.ecr.ap-southeast-2.amazonaws.com oolio-payfac/merchant-service:0.1.2

# Push a custom version tag
docker tag oolio-payfac/merchant-service:0.1.2 oolio-payfac/merchant-service:custom-version

./common/scripts/736923576672.dkr.ecr.ap-southeast-2.amazonaws.com oolio-payfac/merchant-service:custom-version
```

### Step 3: (optional) Update ArgoCD with new image name

If you want to set this newly pushed image tags as the version for your service in your test environment:

1. Navige to [cd.oolio.dev](https://cd.oolio.dev)
2. Open your environment (eg: test-au)
3. Find your service deployment (eg: payfac-merchant)
4. Open the deployment
5. Click on Edit (near Live Manifest view)
6. Find current tag name (`spec/template/spec/containers/0/image`)
7. Edit the image tag name
8. Save

