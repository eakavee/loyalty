import {
  Container,
  Heading,
  Hr,
  Img,
  Link,
  Text,
  render,
} from '@react-email/components';
import { StandardEmailLayout } from '../common';
import { ControlSchema, PayloadSchema } from '../../workflows/welcome-member';

type Props = ControlSchema & PayloadSchema;

export const WelcomeMember = ({
  subject,
  program,
  memberId,
  rewardUrl,
  briefIntroMsg,
  greetingMsg,
}: Props) => {
  // TODO: revise wording and styling
  return (
    <StandardEmailLayout subject={subject}>
      <div style={{ textAlign: 'center', color: '#222222' }}>
        {program.logo && (
          <Img
            src={program.logo}
            style={{
              maxWidth: 300,
              height: 'auto',
              margin: '0 auto 40px auto',
            }}
          />
        )}
        <Container>
          <Heading as="h2">Welcome to {program.name}</Heading>
          <Text>{greetingMsg}</Text>
          <Text>
            Your Member ID is <b>{memberId}</b>
          </Text>
          <Text>{briefIntroMsg}</Text>
          {rewardUrl && (
            <>
              <Text style={{ fontWeight: 'bold' }}>
                View points and rewards on our app!
              </Text>
              <Link
                style={{
                  display: 'inline-block',
                  fontSize: 14,
                  color: 'white',
                  paddingTop: 12,
                  paddingBottom: 12,
                  paddingLeft: 16,
                  paddingRight: 16,
                  borderRadius: 4,
                  backgroundColor: '#000',
                  textDecoration: 'none',
                  marginBottom: 20,
                }}
                href={rewardUrl}
              >
                View My Rewards
              </Link>
            </>
          )}
        </Container>
        <Hr />
        <Container>
          <Heading as="h3">How does it work?</Heading>
          <Heading as="h4">1</Heading>
          <Text>
            Order in-store or online using your phone number or member card
          </Text>
          <Heading as="h4">2</Heading>
          {program.earningRules.map((rule, idx) => (
            <Text key={idx}>{rule}</Text>
          ))}
          <Heading as="h4">3</Heading>
          <Text>Use your {program.term} to redeem your exclusive rewards!</Text>
          <Text>
            Thank you for choosing to join {program.name}! We look forward to
            serving you.
          </Text>
        </Container>
      </div>
    </StandardEmailLayout>
  );
};

export const renderEmail = (
  controls: ControlSchema,
  payload: PayloadSchema,
) => {
  return render(<WelcomeMember {...controls} {...payload} />);
};
