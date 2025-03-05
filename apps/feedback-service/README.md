# Feedback Service

`feedback-service` is the backend API service for Oolio Feedback app. It provides endpoints to manage feedback sessions, interact with customer data, and analyse feedback for insights.

## End Points

- `POST`: `/api/feedback/start`: Start a feedback session.
- `POST`: `/api/feedback/chat`: Interact with feedback agent.
- `POST`: `/api/feedback/finish`: End a feedback session.
- `POST`: `/api/feedbacks`: Fetch feedback data.
- `POST`: `/api/feedbacksummaries`: Fetch feedback summaries.

## Getting Started

1. Set AWS & Environment Variables:

```bash
direnv allow .
```

2. install the package dependencies

```bash
uv pip install -e .
```

2. Start Service:

```bash
uv run app.py serve --debug
```

## working with packages

1. Add new package

```bash
uv add package_name
```

2. update the requirement.txt which make affect for docker build

```bash
uv pip compile pyproject.toml -o requirements.txt
```
