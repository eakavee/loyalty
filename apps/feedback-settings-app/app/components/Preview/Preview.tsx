'use client';
import { useState } from 'react';
import styles from './Preview.module.css';
import { InputMultiline } from '@oolio-group/design-ui-react';
import { TONES } from '~/constants/tones';

interface PreviewProps {
  storeName?: string;
  logoUrl?: string | null;
  color?: string;
}

export default function Preview({
  storeName = 'The Terrace Bistro',
  logoUrl,
  color,
}: PreviewProps) {
  const [comment, setComment] = useState('');

  return (
    <div className={styles.content}>
      <div className={styles.modal}>
        <div className={styles.header}>
          {logoUrl ? (
            <img
              src={logoUrl}
              alt={`${storeName} logo`}
              width={150}
              height={50}
            />
          ) : (
            <h1>{storeName}</h1>
          )}
        </div>
        <div className={styles.body}>
          <div className={styles.group}>
            <h2>
              {`On a scale of 1-5, how would you rate your experience at the ${storeName}?`}
            </h2>
            <div className={styles.emojis}>
              {TONES.map((tone, index) => (
                <button key={index} className={styles.emojiButton}>
                  {tone.label}
                </button>
              ))}
            </div>
          </div>
          <div className={styles.group}>
            <InputMultiline
              id="comment"
              placeholder="Leave a comment..."
              value={comment}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) =>
                setComment(e.target.value)
              }
            />
          </div>
        </div>
        <div className={styles.actions}>
          <div className={styles.submitBtn} style={{ backgroundColor: color }}>
            Submit
          </div>
        </div>
      </div>
    </div>
  );
}
