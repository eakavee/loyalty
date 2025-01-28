import styles from './styles.module.css';
import { FeedbackStep } from '@/types/feedback';

interface FeedbackOptionsProps {
  options: { value: string; isSelected: boolean }[];
  onSelectOption: (value: string) => void;
  question: string;
  step: FeedbackStep;
}

export function FeedbackOptions({
  options,
  onSelectOption,
  question,
  step,
}: FeedbackOptionsProps) {
  return (
    <>
      <h1>{question}</h1>
      <div className={styles.choices}>
        {options.map((option, i) => (
          <button
            key={i}
            type="button"
            data-selected={option.isSelected}
            data-step={step}
            onClick={() => onSelectOption(option.value)}
          >
            {option.value}
          </button>
        ))}
      </div>
    </>
  );
}
