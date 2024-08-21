'use client';

import { useRouter } from 'next/navigation';

import styles from './profile.module.css';
import {
  ButtonIcon,
  ButtonText,
  InputEmail,
  InputPhone,
  InputText,
  InputToggle,
  NavigationBar,
  PickerDate,
} from '@oolio-group/design-ui-react';
import { Footer } from '@/components/Footer/Footer';
import { LinkedCard } from '@/components/LinkedCard/LinkedCard';

export default function Profile() {
  const router = useRouter();

  return (
    <main className={styles.screen}>
      <div className={styles.navigation}>
        <NavigationBar
          title="My Profile"
          bgColor="#673AB6"
          actionLeft={{
            id: 'btn-home',
            icon: 'arrow-left',
            action: () => router.push('/home'),
          }}
        />
      </div>
      <div className={styles.content}>
        <section>
          <h2>Profile</h2>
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
            <PickerDate
              id="input-birthday"
              title="Birthday"
              onChange={e => console.log(e)}
            />
            <InputText
              id="input-code"
              title="Postal Code"
              placeholder="Enter postal code..."
            />
          </div>
        </section>
        <section>
          <h2>Linked Cards</h2>
          <div className={styles.linkedCards}>
            <LinkedCard type="Mastercard" digits="2359" />
            <LinkedCard type="VISA" digits="4389" />
          </div>
        </section>
        <section>
          <h2>Preferences</h2>
          <div>
            <InputToggle
              id="toggle-marketing"
              state="on"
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
            />
            <ButtonText
              id="btn-save"
              height={50}
              transparent
              label="Delete Membership"
              buttonStyle="negative"
            />
          </div>
        </section>
      </div>
      <Footer />
    </main>
  );
}
