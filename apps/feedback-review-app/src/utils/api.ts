export const API = {
  FEEDBACK: {
    getFeedbackState: (orderId: string) => `/api/feedback/order/${orderId}`,
    start: (orderId: string) => `/api/feedback/order/${orderId}/start`,
    finish: (orderId: string) => `/api/feedback/order/${orderId}/finish`,
    chat: (orderId: string) => `/api/feedback/order/${orderId}/chat`,
    review: (orderId: string) => `/api/feedback/order/${orderId}/review`,
  },
};
