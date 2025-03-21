import { ButtonText, InputText, Modal } from '@oolio-group/design-ui-react';
import { FeedbackLocationSetting } from '~/types/feedback';
import styles from './styles.module.css';

interface GoogleReviewModalProps {
  editingLocation: FeedbackLocationSetting | null;
  locationSettingMaps: Record<string, FeedbackLocationSetting>;
  errors: Record<keyof FeedbackLocationSetting, string>;
  onDismiss: () => void;
  onSubmit: (enabled: boolean) => void;
  onChangeLocationSetting: (
    locationId: string,
    key: keyof FeedbackLocationSetting,
    value: string | boolean,
  ) => void;
}

export function GoogleReviewModal({
  editingLocation,
  locationSettingMaps,
  errors,
  onDismiss,
  onSubmit,
  onChangeLocationSetting,
}: GoogleReviewModalProps) {
  return (
    <Modal
      show={!!editingLocation}
      id="mdl-configureGoogleReviews"
      title={`${editingLocation?.name} - Google Reviews`}
      type={!editingLocation?.googleReviewEnabled ? 'positive' : 'neutral'}
      onDismiss={{
        action: onDismiss,
      }}
      onConfirm={{
        label: editingLocation?.googleReviewEnabled ? 'Save' : 'Enable',
        action: () => onSubmit(true),
      }}
      secondaryButtons={
        editingLocation?.googleReviewEnabled ? (
          <ButtonText
            label="Disable"
            buttonStyle="negativeLight"
            onClick={() => onSubmit(false)}
          />
        ) : undefined
      }
    >
      <p>
        You can find your Google Review Link by signing into your Google
        Business Profile, selecting your business, and clicking on &quot;Share
        review form.&quot;
      </p>
      <InputText
        id="google-review-link"
        title="Google Review Link"
        value={
          locationSettingMaps?.[editingLocation?.id || '']?.googleReviewLink
        }
        onChange={value => {
          const locationId = editingLocation?.id as string;
          onChangeLocationSetting(
            locationId,
            'googleReviewLink',
            value.target.value,
          );
        }}
        placeholder="Enter review link..."
        errorMessage={errors.googleReviewLink}
        containerStyles={styles.googleReviewLinkInput}
      />
    </Modal>
  );
}
