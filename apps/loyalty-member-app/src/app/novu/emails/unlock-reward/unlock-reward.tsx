import { StandardEmailLayout } from '../common';
import { ControlSchema, PayloadSchema } from '../../workflows/unlock-reward';
import {
  Container,
  Img,
  Heading,
  Text,
  Link,
  render,
} from '@react-email/components';

type Props = ControlSchema & PayloadSchema;

export const UnlockReward = ({
  subject,
  program,
  memberId,
  rewardUrl,
  redeemInstructionsMsg,
  thankYouMsg,
}: Props) => {
  const rewardNames = program.rewards.join(', ');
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
          <Heading as="h2">
            {`You've earned ${
              program.rewards.length > 1 ? 'new rewards' : 'a new reward'
            }!`}
          </Heading>
          <Text>
            {`You've just earned "${rewardNames}" ${
              program.rewards.length > 1 ? 'rewards' : 'reward'
            } as part of being a member
            of our loyalty program!`}
          </Text>
          <Text>{thankYouMsg}</Text>
          <Text>{redeemInstructionsMsg}</Text>
          <Text>
            Your Member ID is <b>{memberId}</b>
          </Text>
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
  return render(<UnlockReward {...controls} {...payload} />);
};
