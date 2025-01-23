/* eslint-disable @typescript-eslint/no-explicit-any */
import { Icon } from '@oolio-group/design-ui-react';
import styles from './SidePanel.module.css';
import { capitalCase } from 'change-case';

interface Props {
  open: boolean;
  feedback?: any;
  onClose: () => void;
}

export function SidePanel({ open, feedback, onClose }: Props) {
  if (!open || !feedback) return null;

  const {
    start_question,
    start_responses,
    positive_question,
    positive_responses,
    negative_question,
    negative_responses,
  } = feedback;

  const showStart = start_question && start_responses;
  const showPositive = positive_question && positive_responses;
  const showNegative = negative_question && negative_responses;

  return (
    <dialog open={open}>
      <div className={styles.overlay}>
        <div className={styles.panel}>
          <div className={styles.header}>
            <button onClick={onClose}>
              <Icon name="times" color="var(--text)" />
            </button>
            <p>Feedback Details</p>
          </div>
          <div className={styles.info}>
            <div className={styles.row}>
              <h2>Customer</h2>
              <p>{feedback.customer_name || 'Unknown Customer'}</p>
            </div>
            <div className={styles.row}>
              <h2>Order Type</h2>
              <p>{capitalCase(feedback.order_type)}</p>
            </div>
            {showStart && (
              <div className={styles.row}>
                <h2>{`Q: ${feedback.start_question}`}</h2>
                <p>{feedback.start_responses}</p>
              </div>
            )}
            {showPositive && (
              <div className={styles.row}>
                <h2>{`Q: ${feedback.positive_question}`}</h2>
                <p>{feedback.positive_responses}</p>
              </div>
            )}
            {showNegative && (
              <div className={styles.row}>
                <h2>{`Q: ${feedback.negative_question}`}</h2>
                <p>{feedback.negative_responses}</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </dialog>
  );
}
