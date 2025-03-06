'use client';

import { useCallback, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useForm } from 'react-hook-form';
import dayjs from 'dayjs';
import { z as zod } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { Member } from '@oolio-group/loyalty-sdk';
import {
  Alert,
  ButtonText,
  Message,
  PhoneValue,
  showNotification,
} from '@oolio-group/design-ui-react';
import { COUNTRIES, DEFAULT_COUNTRY } from '@oolio-group/design-common';

import { Form } from '@/components/hook-form';
import { Field } from '@/components/hook-form/Fields';
import { ProfileSchema } from '@/components/hook-form/schemas/profile.schema';
import { deleteMembership, updateMember } from '@/actions/member';
import { useProgramContext } from '@/components/program';
import styles from './profile.module.css';
import { MSG_SHARE_BIRTHDAY } from '@/lib/content';

// ----------------------------------------------------------------------

export type ProfileSchemaType = zod.infer<typeof ProfileSchema>;

export type Props = {
  member: Member;
  birthdayRewardRuleEnabled: boolean;
};

export default function ProfileForm({
  member,
  birthdayRewardRuleEnabled,
}: Props) {
  const router = useRouter();

  const [loading, setLoading] = useState(false);
  const [showDeletionDialog, setShowDeletionDialog] = useState(false);
  const { slug, program } = useProgramContext();

  const phone: PhoneValue = {
    phoneNumber: member.phone.substring(member.phone.indexOf(' ') + 1),
    country:
      COUNTRIES.find(
        country =>
          country.callingCode ===
          member.phone.substring(0, member.phone.indexOf(' ')),
      ) || DEFAULT_COUNTRY,
  };

  const defaultValues = {
    firstName: member?.firstName,
    lastName: member?.lastName,
    phone,
    email: member?.email,
    dob: member?.dob ? dayjs(member.dob).toDate() : undefined,
    postalCode: member?.preferredAddress?.postalCode,
    marketing: member?.preferences?.marketingEmails ? 'on' : 'off',
  };

  const methods = useForm<ProfileSchemaType>({
    resolver: zodResolver(ProfileSchema),
    defaultValues,
    mode: 'all',
  });

  const {
    handleSubmit,
    formState: { errors },
  } = methods;

  const onSubmit = handleSubmit(async data => {
    try {
      setLoading(true);
      if (data.dob) {
        // Get exact birthday date as selected by the member on the form
        data.dob = dayjs(data.dob).format('YYYY-MM-DD');
      }

      const response = await updateMember(
        program.orgId,
        member.id,
        data,
        program.pageSlug!,
      );

      if ('error' in response && response.error) {
        showNotification({
          message: response.message,
          type: 'toast',
          style: 'negative',
        });
      } else {
        showNotification({
          message: 'Profile updated successfully!',
          type: 'toast',
          style: 'positive',
        });
      }
    } catch (err) {
      showNotification({
        message: err instanceof Error ? err.message : 'Error',
        type: 'toast',
        style: 'negative',
      });
    } finally {
      setLoading(false);
    }
  });

  const handleDeleteMembership = useCallback(async () => {
    setLoading(true);
    try {
      // Confirm deletion and redirect to home page
      await deleteMembership(program.orgId, member.id, slug);
      router.push(`/${slug}`);
      showNotification({
        message: 'Membership deleted successfully!',
        type: 'toast',
        style: 'positive',
      });
    } catch (error) {
      showNotification({
        message: 'Something went wrong!',
        type: 'toast',
        style: 'negative',
      });
    } finally {
      setLoading(false);
    }
  }, [setLoading, router, member.id, program.orgId, slug]);

  return (
    <div>
      <Form methods={methods} onSubmit={onSubmit} className={styles.content}>
        <section>
          <h2>Profile</h2>
          <div className={styles.form}>
            <Field.Text
              name="firstName"
              id="input-firstName"
              title="First Name"
              placeholder="Enter first name..."
              errorMessage={
                errors.firstName?.message && errors.lastName?.message
              }
            />
            <Field.Text
              name="lastName"
              id="input-lastName"
              title="Last Name"
              placeholder="Enter last name..."
              errorMessage={
                errors.firstName?.message && errors.lastName?.message
              }
            />
            <Field.Phone name="phone" id="input-phone" title="Phone Number" />
            <Field.Email name="email" id="input-email" title="Email Address" />
            <div>
              <Field.PickerDate
                name="dob"
                id="pick-birthday"
                title="Birthday"
                disabled={!!member?.dob}
              />
              {birthdayRewardRuleEnabled && !member?.dob && (
                <Message
                  id="msg-birthday"
                  message={MSG_SHARE_BIRTHDAY}
                  type="neutral"
                  containerStyles={styles.msgBirthday}
                />
              )}
            </div>
            <Field.Text
              name="postalCode"
              id="input-postalCode"
              title="Postal Code"
              placeholder="0000"
            />
          </div>
        </section>
        <section>
          <h2>Preferences</h2>
          <div>
            <Field.Toggle
              name="marketing"
              id="toggle-marketing"
              title="Marketing Emails"
              containerStyles={styles.toggle}
            />
          </div>
        </section>
        <section>
          <div className={styles.actions}>
            <ButtonText
              id="btn-save"
              height={50}
              label="Update Profile"
              buttonStyle="positive"
              loading={loading}
            />
            <ButtonText
              id="btn-delete"
              type="button"
              height={50}
              transparent
              label="Delete Membership"
              buttonStyle="negative"
              onClick={() => setShowDeletionDialog(true)}
            />
          </div>
        </section>
      </Form>
      <Alert
        id="alert-delete"
        show={showDeletionDialog}
        title="Delete Membership"
        style="negative"
        message={`Are you sure you want to delete your membership data? This will delete all data regarding your membership i.e. points, rewards and other such details. Note that, this is a irreversible change.`}
        onDismiss={{
          disabled: loading,
          action: () => setShowDeletionDialog(false),
        }}
        onConfirm={{
          loading,
          action: handleDeleteMembership,
        }}
      />
    </div>
  );
}
