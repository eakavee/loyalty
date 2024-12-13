import {
  Column,
  Container,
  Heading,
  Img,
  Link,
  Row,
  Section,
  Text,
  render,
} from '@react-email/components';
import { StandardEmailLayout } from '../common';
import { ControlSchema, PayloadSchema } from '../../workflows/summary';

type Props = ControlSchema & PayloadSchema;

export const Summary = ({
  subject,
  program,
  member,
  rewardUrl,
  pointsUpdateMessage,
  appLinkText,
  redeemRewardsMessage,
}: Props) => {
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
          <Heading as="h2">{program.name} Summary</Heading>
          <Text>
            Your Member ID is <b>{member.memberId}</b>
          </Text>
          <Text>{pointsUpdateMessage}</Text>
          <Text>
            Your current balance is <b>{member.balance} </b>
            {program.term.toLowerCase()}!
          </Text>
          {program.rewards.length > 0 && (
            <>
              <Section
                style={{
                  borderCollapse: 'collapse',
                  margin: '40px 0',
                }}
              >
                <Row
                  style={{
                    borderRadius: 4,
                    backgroundColor: '#fafafa',
                  }}
                >
                  <Column
                    style={{
                      lineHeight: '20px',
                      fontWeight: 'bold',
                      textAlign: 'left',
                      padding: '12px',
                      fontSize: '14px',
                    }}
                  >
                    Available Rewards
                  </Column>
                  <Column
                    style={{
                      lineHeight: '20px',
                      fontWeight: 'bold',
                      textAlign: 'right',
                      padding: '12px',
                      fontSize: '14px',
                    }}
                  >
                    Points
                  </Column>
                </Row>
                {program.rewards.map((reward, index) => (
                  <Row
                    style={{
                      borderBottomWidth: 1,
                      borderBottomStyle: 'solid',
                      borderBottomColor: '#e5e5e5',
                    }}
                    key={index}
                  >
                    <Column
                      style={{
                        padding: '10px 20px',
                        verticalAlign: 'top',
                        textAlign: 'left',
                      }}
                    >
                      <Text
                        style={{
                          color: '#333',
                          fontSize: '14px',
                          margin: '0',
                        }}
                      >
                        {reward.name}
                      </Text>
                      {reward.location && (
                        <Text
                          style={{
                            color: '#666',
                            fontSize: '12px',
                            margin: '0',
                          }}
                        >
                          {reward.location.join(', ')}
                        </Text>
                      )}
                    </Column>
                    <Column
                      style={{
                        padding: '10px 20px',
                        verticalAlign: 'top',
                        textAlign: 'right',
                      }}
                    >
                      <Text
                        style={{
                          color: '#333',
                          fontSize: '14px',
                          margin: '0',
                        }}
                      >
                        {reward.points || 'N/A'}
                      </Text>
                    </Column>
                  </Row>
                ))}
              </Section>
            </>
          )}
          <Text>
            <b>{appLinkText}</b>
          </Text>
          <Text>{redeemRewardsMessage}</Text>
          {rewardUrl && (
            <>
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
      </div>
    </StandardEmailLayout>
  );
};

export const renderEmail = (
  controls: ControlSchema,
  payload: PayloadSchema,
) => {
  return render(<Summary {...controls} {...payload} />);
};
