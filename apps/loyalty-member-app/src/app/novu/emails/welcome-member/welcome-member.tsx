import { Button, Container, Img, Text, render } from '@react-email/components';
import { StandardEmailLayout } from '../common';
import { ControlSchema, PayloadSchema } from '../../workflows/welcome-member';

type Props = ControlSchema & PayloadSchema;

export const WelcomeMember = ({
  subject,
  program,
  memberId,
  rewardUrl,
}: Props) => {
  // TODO: revise wording and styling
  return (
    <StandardEmailLayout subject={subject}>
      {program.logo && (
        <Container>
          <Img src={program.logo} />
        </Container>
      )}
      <Container>
        <Text>Welcome to {program.name}</Text>
        <Text>
          We are thrilled to have you on board. As a valued member, you will
          enjoy exclusive benefits, special discounts, and other unique offers.
        </Text>
        <Text>Your Member ID is {memberId}</Text>
        <Text>
          Your loyalty points are ready to be earned with every purchase. Start
          shopping and watch your rewards grow!
        </Text>
        {rewardUrl && (
          <>
            <Text>View points and rewards on our app!</Text>
            <Button>View My Rewards</Button>
          </>
        )}
      </Container>
    </StandardEmailLayout>
  );
};

export const renderEmail = (
  controls: ControlSchema,
  payload: PayloadSchema,
) => {
  return render(<WelcomeMember {...controls} {...payload} />);
};
