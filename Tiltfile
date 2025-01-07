docker_compose('./deploy/docker-compose.yml', project_name = 'loyalty')
docker_compose('./deploy/nats.yml', project_name = 'loyalty')

docker_build(
  'loyalty/management-app',
  context = '.',
  dockerfile = './common/docker/node-dev.Dockerfile',
  build_args = {
    'GITHUB_TOKEN': os.getenv('GITHUB_TOKEN'),
    'PACKAGE': 'loyalty-management-app',
  },
  only = [
    './apps/loyalty-management-app',
    'packages',
    'bun.lockb',
    'bunfig.toml',
    'package.json',
  ],
  live_update = [
    sync('./apps/loyalty-management-app', '/usr/src/app/apps/loyalty-management-app')
  ]
)

docker_build(
  'loyalty/member-app',
  context = '.',
  dockerfile = './common/docker/node-dev.Dockerfile',
  build_args = {
    'GITHUB_TOKEN': os.getenv('GITHUB_TOKEN'),
    'PACKAGE': 'loyalty-member-app',
  },
  only = [
    './apps/loyalty-member-app',
    'packages',
    'bun.lockb',
    'bunfig.toml',
    'package.json',
  ],
  live_update = [
    sync('./apps/loyalty-member-app', '/usr/src/app/apps/loyalty-member-app')
  ]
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
    './packages/eventstreaming',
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

