DOCKERFILE_TYPE=$1
PROJECT=$2
PACKAGE=$3

# PACKAGE_NAME=$(node -p "require('./package.json').name")
DOCKERFILE_PATH="../../common/docker/${DOCKERFILE_TYPE}.Dockerfile"
VERSION=$(node -p "require('./package.json').version")
TAG1="oolio-$PROJECT/$PACKAGE:$VERSION"
TAG2="oolio-$PROJECT/$PACKAGE:latest"

TAG2_ARG="-t $TAG2"
if [ "$IS_LATEST_TAG" = "true" ]; then
    echo "adding latest tag"
else
    TAG2_ARG=""
    echo "skipping latest tag"
fi

docker build \
  -f $DOCKERFILE_PATH \
  -t $TAG1 $TAG2_ARG \
  --build-arg PACKAGE="$PROJECT-$PACKAGE" --build-arg GITHUB_TOKEN=$GITHUB_TOKEN  --build-arg INFRAGISTICS_TOKEN=$INFRAGISTICS_TOKEN \
  --platform="linux/amd64" \
  ../../
