import {
  ButtonIcon,
  ButtonText,
  LoadingIndicator,
} from '@oolio-group/design-ui-react';
import { FeedbackStep } from '@/types';
import styles from './styles.module.css';
import { stepNavigator } from '@/helper/stepNavigation';

interface FeedbackActionsProps {
  step: FeedbackStep;
  loading: boolean;
  onBack: () => void;
  onContinue: () => void;
  onSubmit: () => void;
  onNothing: () => void;
  themeColor?: string;
  disabled?: boolean;
}

export function FeedbackActions({
  step,
  loading,
  onBack,
  onContinue,
  onSubmit,
  onNothing,
  themeColor,
  disabled,
}: FeedbackActionsProps) {
  const showBackButton = stepNavigator.isShowBackButton(step);
  const showSubmitButton = stepNavigator.isShowSubmitButton(step);
  const showNothingButton = stepNavigator.isShowNothingButton(step);

  return (
    <div className={styles.actions}>
      <>
        <div className={styles.btnContainer}>
          {showBackButton && (
            <ButtonIcon
              id="btn-back"
              buttonStyle="interface"
              disabled={loading}
              onClick={onBack}
              icon="arrow-left"
              className={styles.backBtn}
              size={50}
            />
          )}
          <button
            id="btn-continue"
            className={styles.continueBtn}
            style={{ backgroundColor: themeColor || 'var(--primary)' }}
            onClick={showSubmitButton ? onSubmit : onContinue}
            data-disabled={disabled}
            disabled={loading || disabled}
          >
            {loading ? (
              <LoadingIndicator color="white" />
            ) : showSubmitButton ? (
              'Submit'
            ) : (
              'Continue'
            )}
          </button>
        </div>
      </>
      {showNothingButton && (
        <ButtonText
          id="btn-nothing"
          height={50}
          label="Nothing"
          disabled={loading}
          buttonStyle="interface"
          onClick={onNothing}
        />
      )}
    </div>
  );
}
