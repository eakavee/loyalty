import { InputMultiline } from '@oolio-group/design-ui-react';
import { TONES } from '@/constants/tones';
import styles from './styles.module.css';

interface ReviewScreenProps {
  reviewText: string;
  selectedTone: number;
  isSubmitting: boolean;
  onReviewTextChange: (text: string) => void;
  onToneChange: (tone: number) => void;
}

export function ReviewScreen({
  reviewText,
  selectedTone,
  isSubmitting,
  onReviewTextChange,
  onToneChange,
}: ReviewScreenProps) {
  return (
    <>
      <div className={styles.group}>
        <h1>Select the tone of your review...</h1>
        <div className={styles.tones}>
          {TONES.map(({ label, value }, index) => (
            <button
              key={index}
              disabled={isSubmitting}
              data-selected={value === selectedTone}
              onClick={() => onToneChange(value)}
            >
              {label}
            </button>
          ))}
        </div>
      </div>
      <div style={{ marginTop: 32 }} className={styles.group}>
        <h1>Did we get your review right?</h1>
        <InputMultiline
          id="preview"
          lines={3}
          disabled={isSubmitting}
          value={reviewText}
          onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) =>
            onReviewTextChange(e.target.value)
          }
        />
      </div>
    </>
  );
}
