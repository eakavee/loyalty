declare global {
  namespace NodeJS {
    interface ProcessEnv {
      FEEDBACK_SERVICE_HOST?: string;
      FEEDBACK_API_KEY?: string;
    }
  }
}

export {};
