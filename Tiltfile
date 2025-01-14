config.define_string_list(
    "profiles",
    args=True,
    usage="custom services running in compose. 'loyalty', 'feedback'",
)
cfg = config.parse()
profiles = cfg.get("profiles", ["loyalty"])


def loyalty_docker_build():
    docker_build(
        "loyalty/management-app",
        context=".",
        dockerfile="./common/docker/node-dev.Dockerfile",
        build_args={
            "GITHUB_TOKEN": os.getenv("GITHUB_TOKEN"),
            "PACKAGE": "loyalty-management-app",
        },
        only=[
            "./apps/loyalty-management-app",
            "packages",
            "bun.lockb",
            "bunfig.toml",
            "package.json",
        ],
        live_update=[
            sync(
                "./apps/loyalty-management-app",
                "/usr/src/app/apps/loyalty-management-app",
            )
        ],
    )

    docker_build(
        "loyalty/member-app",
        context=".",
        dockerfile="./common/docker/node-dev.Dockerfile",
        build_args={
            "GITHUB_TOKEN": os.getenv("GITHUB_TOKEN"),
            "PACKAGE": "loyalty-member-app",
        },
        only=[
            "./apps/loyalty-member-app",
            "packages",
            "bun.lockb",
            "bunfig.toml",
            "package.json",
        ],
        live_update=[
            sync("./apps/loyalty-member-app", "/usr/src/app/apps/loyalty-member-app")
        ],
    )

    docker_build(
        "loyalty/management-service",
        context=".",
        dockerfile="./common/docker/go.Dockerfile",
        build_args={
            "PACKAGE": "loyalty-management-service",
            "GITHUB_TOKEN": os.getenv("GITHUB_TOKEN"),
        },
        only=[
            "./apps/loyalty-management-service",
            "./packages/eventstreaming",
            "go.mod",
            "go.sum",
        ],
    )

    docker_build(
        "loyalty/management-authz",
        context=".",
        dockerfile="./common/docker/opa.Dockerfile",
        build_args={
            "PACKAGE": "loyalty-management-authz",
        },
        only=[
            "./apps/loyalty-management-authz",
        ],
    )


def feedback_build():
    docker_build(
        "feedback/settings-app",
        context=".",
        dockerfile="./common/docker/node.Dockerfile",
        build_args={
            "GITHUB_TOKEN": os.getenv("GITHUB_TOKEN"),
            "PACKAGE": "feedback-settings-app",
        },
        only=[
            "./apps/feedback-settings-app",
            "packages",
            "bun.lockb",
            "bunfig.toml",
            "package.json",
        ],
        # live_update=[
        #     sync(
        #         "./apps/feedback-settings-app",
        #         "/usr/src/app/apps/feedback-settings-app",
        #     ),
        # ],
    )

    docker_build(
        "feedback/service",
        context=".",
        dockerfile="./common/docker/python.Dockerfile",
        build_args={
            "PACKAGE": "feedback-service",
        },
        only=[
            "./apps/feedback-service",
        ],
        live_update=[
            sync(
                "./apps/feedback-service",
                "/usr/src/app/apps/feedback-service",
            ),
        ],
    )

    docker_build(
        "feedback/review-app",
        context=".",
        dockerfile="./common/docker/node-dev.Dockerfile",
        build_args={
            "GITHUB_TOKEN": os.getenv("GITHUB_TOKEN"),
            "PACKAGE": "feedback-review-app",
        },
        only=[
            "./apps/feedback-review-app",
            "packages",
            "bun.lockb",
            "bunfig.toml",
            "package.json",
        ],
        live_update=[
            sync(
                "./apps/feedback-review-app",
                "/usr/src/app/apps/feedback-review-app",
            ),
        ],
    )


if "loyalty" in profiles:
    loyalty_docker_build()
    docker_compose("./deploy/docker-compose.yml", project_name="loyalty")
    docker_compose("./deploy/nats.yml", project_name="loyalty")

if "feedback" in profiles:
    feedback_build()
    docker_compose("./deploy/docker-compose-feedback.yml", project_name="feedback")
