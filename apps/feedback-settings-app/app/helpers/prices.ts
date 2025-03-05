export const convertCentsToPrice = (unitPrice?: number): string => {
  if (!unitPrice) return `0`;
  return (unitPrice / 100).toFixed(2);
};
