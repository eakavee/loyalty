import style from '../src/app/[slug]/page.module.css';

export const getBackgroundColorBrightness = (
  backgroundColor?: string,
): number => {
  if (!backgroundColor) return 0;
  const hex = backgroundColor.replace('#', '');
  const r = parseInt(hex.substring(0, 2), 16);
  const g = parseInt(hex.substring(2, 4), 16);
  const b = parseInt(hex.substring(4, 6), 16);
  const brightness = (299 * r + 587 * g + 114 * b) / 1000;

  return brightness;
};

export const getButtonTextStyles = (backgroundColor?: string) => {
  const brightness = getBackgroundColorBrightness(backgroundColor);
  return brightness > 120 ? style.btnTextDark : style.btnTextLight;
};
