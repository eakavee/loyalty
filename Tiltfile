docker_compose('./deploy/docker-compose.yml', project_name='loyalty')

# TODO: apply live_update
docker_build(
  'loyalty/management-app',
  context = '.',
  dockerfile = './common/docker/node.Dockerfile',
  build_args = {
    'GITHUB_TOKEN': os.getenv('GITHUB_TOKEN'),
    'PACKAGE': 'loyalty-management-app',
  },
  only = [
    './apps/loyalty-management-app',
    'bun.lockb',
    'bunfig.toml',
    'package.json',
  ],
)

docker_build(
  'loyalty/member-app',
  context = '.',
  dockerfile = './common/docker/node.Dockerfile',
  build_args = {
    'GITHUB_TOKEN': os.getenv('GITHUB_TOKEN'),
    'PACKAGE': 'loyalty-member-app',
  },
  only = [
    './apps/loyalty-member-app',
    'bun.lockb',
    'bunfig.toml',
    'package.json',
  ],
)

docker_build(
  'loyalty/management-service',
  context = '.',
  dockerfile = './common/docker/go.Dockerfile',
  build_args = {
    'PACKAGE': 'loyalty-management-service',
    'GITHUB_TOKEN': os.getenv('GITHUB_TOKEN')
  },
  only = [
    './apps/loyalty-management-service',
    'go.mod',
    'go.sum',
  ],
)

docker_build(
  'loyalty/management-authz',
  context = '.',
  dockerfile = './common/docker/opa.Dockerfile',
  build_args = {
    'PACKAGE': 'loyalty-management-authz',
  },
  only = [
    './apps/loyalty-management-authz',
  ],
)

