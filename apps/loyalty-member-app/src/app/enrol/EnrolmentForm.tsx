'use client';

import {
  ButtonText,
  InputEmail,
  InputPhone,
  InputText,
  SelectDate,
} from '@oolio-group/design-ui-react';
import styles from './enrol.module.css';

export const EnrolmentForm = () => {
  // TODO: add react-hook-form for validation
  return (
    <>
      <div className={styles.form}>
        <InputText
          id="input-firstName"
          title="First Name"
          placeholder="Enter first name..."
        />
        <InputText
          id="input-lastName"
          title="Last Name"
          placeholder="Enter last name..."
        />
        <InputPhone id="input-phone" title="Phone Number" />
        <InputEmail id="input-email" title="Email Address" />
        <SelectDate
          id="pick-birthday"
          title="Birthday"
          value={new Date()}
          onChange={() => {}}
        />
        <InputText
          numericOnly
          id="input-postalCode"
          title="Postal Code"
          placeholder="Enter postal code..."
        />
      </div>
      <div className={styles.footer}>
        <ButtonText
          id="btn-enrol"
          height={50}
          label="Enrol"
          onClick={() => {}}
          buttonStyle="primary"
        />
        <p>
          By joining our loyalty program, you understand that your personal
          information will be handled in accordance with our{' '}
          <a
            target="_blank"
            href="https://www.oolio.com/legal/oolio-platform/privacy-policy"
          >
            Privacy Policy
          </a>
          .
        </p>
      </div>
    </>
  );
};
