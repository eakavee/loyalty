import {
  ButtonIcon,
  ButtonText,
  InputToggle,
  ScreenFooter,
  Section,
  showNotification,
} from '@oolio-group/design-ui-react';
import { LoaderFunctionArgs, MetaFunction } from '@remix-run/node';
import {
  useFetcher,
  useLoaderData,
  useRouteLoaderData,
} from '@remix-run/react';
import { useEffect, useState } from 'react';
import Layout from '~/components/Layout/AdminLayout';
import RewardRuleModal from '~/components/Modals/RewardRule/RewardRuleModal';
import {
  Program,
  Location,
  RewardRule,
  EventType,
  Status,
  ApiResponse,
} from '~/models';
import { processAuth } from '~/services/authentication.server';
import { loader as adminLoader } from './admin';
import { getEventRewardRule } from '~/services/reward-rules.server';
import ToggleableInfoCard from '~/components/ToggleableInfoCard/EngagementRewardRow';

export const meta: MetaFunction = () => {
  return [{ title: 'Engagement' }];
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);
  const rewardRule = await getEventRewardRule(org.id);
  return {
    orgId: org.id,
    rewardRule,
  };
};

export default function EngagementSettings() {
  const { orgId, rewardRule } = useLoaderData<typeof loader>();
  const [showRuleModal, setShowRuleModal] = useState(false);
  const [enableSignUp, setEnableSignUp] = useState<boolean>(false);
  const [message, setMessage] = useState<string>('');
  const { data, ...fetcher } = useFetcher();
  const locations = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.locations as Location[];
  const program = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.program as Program;

  useEffect(() => {
    setEnableSignUp(rewardRule?.[EventType.SIGN_UP]?.isActive ?? false);
  }, [rewardRule]);

  useEffect(() => {
    if ((data as ApiResponse)?.status === Status.BAD_REQUEST) {
      (data as ApiResponse)?.errors?.map(err => {
        showNotification({
          message: err.message,
          type: 'toast',
          style: 'negative',
        });
      });
    } else if (
      // null case handles the case for delete
      message &&
      (data === null || (data && !(data as ApiResponse)?.status))
    ) {
      showNotification({
        message: message,
        type: 'toast',
        style: 'positive',
      });
      setMessage('');
    }
  }, [data, message]);

  const onCreateRewardRule = (data: RewardRule) => {
    try {
      fetcher.submit(
        { ...data, isActive: enableSignUp },
        {
          method: 'POST',
          action: `/admin/reward-rules/action/create?orgId=${orgId}`,
          encType: 'application/json',
        },
      );
      if (fetcher.state === 'idle') {
        setMessage('Reward created successfully!');
        setShowRuleModal(false);
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while creating reward!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onUpdateRewardRule = (data: RewardRule | undefined) => {
    if (!data) {
      return;
    }
    try {
      fetcher.submit(
        { ...data, isActive: enableSignUp },
        {
          method: 'PUT',
          action: `/admin/reward-rules/${data.id}/action/update?orgId=${orgId}`,
          encType: 'application/json',
        },
      );
      if (fetcher.state === 'idle') {
        setMessage('Reward updated successfully!');
        setShowRuleModal(false);
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while updating reward!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onToggleSignup = () => {
    setEnableSignUp(!enableSignUp);
    if (!rewardRule?.[EventType.SIGN_UP]) {
      setShowRuleModal(true);
    }
  };

  const onHideSignUpModal = () => {
    setShowRuleModal(false);
    if (!rewardRule?.[EventType.SIGN_UP]) {
      setEnableSignUp(false);
    }
  };

  return (
    <Layout
      data-test-id="layout-engagement-settings"
      title="Engagement"
      footer={
        <ScreenFooter
          rhs={
            <ButtonText
              label="Save"
              buttonStyle="positive"
              type="button"
              loading={fetcher.state !== 'idle'}
              disabled={
                enableSignUp === (rewardRule?.[EventType.SIGN_UP] ?? false)
              }
              data-test-id="btn-program-save"
              onClick={() =>
                onUpdateRewardRule(rewardRule?.[EventType.SIGN_UP])
              }
            />
          }
        />
      }
    >
      <Section
        id="main-section"
        title="Engagement Rewards"
        subtitle="Create rewards to engage members at moments like sign-up and birthdays."
        data-test-id="section-reward-rule"
      >
        <InputToggle
          id="toggle-signup-reward"
          title="Sign Up Rewards"
          subtitle="When enabled, your members will receive a reward on enrollment."
          type="switch"
          onToggle={onToggleSignup}
          state={enableSignUp ? 'on' : 'off'}
        />
        {rewardRule?.[EventType.SIGN_UP] != undefined ? (
          <ToggleableInfoCard
            title={rewardRule?.[EventType.SIGN_UP]?.name}
            description={rewardRule?.[EventType.SIGN_UP]?.description}
            onAction={() => {
              setShowRuleModal(prevState => !prevState);
            }}
          />
        ) : null}
        <RewardRuleModal
          selectedRule={rewardRule?.[EventType.SIGN_UP]}
          onCreateAndUpdate={
            !rewardRule?.[EventType.SIGN_UP]
              ? onCreateRewardRule
              : onUpdateRewardRule
          }
          allLocations={locations}
          showModal={showRuleModal}
          program={program}
          onHide={onHideSignUpModal}
          orgId={orgId}
          isEventBased={true}
          disableEdit={!enableSignUp}
        />
      </Section>
    </Layout>
  );
}
