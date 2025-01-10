# env GITHUB_SHA
REGISTRY=$1
IMAGE_TAGS=$2

for source_tag in $IMAGE_TAGS; do
  # oolio-insights/service:1.0.0 ==> oolio-insights/service
  repo=$(node -p "\`$source_tag\`.split(':')[0]")

  # ignore, An error occured when calling createRepository. Repository with name xx already exists
  create_repo=$(aws ecr create-repository --repository-name $repo --region $AWS_REGION --image-tag-mutability IMMUTABLE)

  # Tag image with ecr registry name and push to ecr
  final_tag="$REGISTRY/$source_tag"
  docker tag $source_tag $final_tag
  docker push $final_tag
done
