import { Icon } from '@oolio-group/design-ui-react';
import styles from './SidePanel.module.css';
import { capitalCase } from 'change-case';
import { Feedback } from '~/types/feedback';

interface Props {
  open: boolean;
  feedback?: Feedback;
  onClose: () => void;
}

export function SidePanel({ open, feedback, onClose }: Props) {
  if (!open || !feedback) return null;

  const { data = [] } = feedback;
  const formattedData = data
    .filter(x => x.selections.length > 0)
    .map(stepData => {
      const { question, selections } = stepData;
      const responses = selections.join(', ');
      return { question, responses, id: stepData.step };
    });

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
            {formattedData.length &&
              formattedData.map(({ question, responses, id }) => (
                <div key={id} className={styles.row}>
                  <h2>{`Q: ${question}`}</h2>
                  <p>{responses}</p>
                </div>
              ))}
          </div>
        </div>
      </div>
    </dialog>
  );
}
