import {
  InputToggle,
  Section,
  showNotification,
} from '@oolio-group/design-ui-react';
import { LoaderFunctionArgs, MetaFunction } from 'react-router';
import { useFetcher, useLoaderData, useRouteLoaderData } from 'react-router';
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
import styles from '~/styles/admin.engagement.module.css';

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
  const [showRewardModal, setShowRewardModal] = useState<
    Partial<Record<EventType, boolean>>
  >({});
  const [enableRewards, setEnableRewards] = useState<
    Partial<Record<EventType, boolean>>
  >({});

  const [message, setMessage] = useState<string>('');
  const { data, ...fetcher } = useFetcher();
  const locations = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.locations as Location[];
  const program = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.program as Program;

  useEffect(() => {
    setEnableRewards({
      [EventType.SIGN_UP]: !!rewardRule?.[EventType.SIGN_UP]?.isActive,
      [EventType.BIRTHDAY]: !!rewardRule?.[EventType.BIRTHDAY]?.isActive,
    });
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
    if (!data) {
      return;
    }

    try {
      fetcher.submit(
        { ...data, isActive: true },
        {
          method: 'POST',
          action: `/admin/reward-rules/action/create?orgId=${orgId}`,
          encType: 'application/json',
        },
      );
      if (fetcher.state === 'idle') {
        setMessage('Reward created successfully!');
        setShowRewardModal({});
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while creating reward!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onUpdateRewardRule = (data: RewardRule) => {
    if (!data) {
      return;
    }
    try {
      fetcher.submit(data, {
        method: 'PUT',
        action: `/admin/reward-rules/${data.id}/action/update?orgId=${orgId}`,
        encType: 'application/json',
      });
      if (fetcher.state === 'idle') {
        setMessage('Reward updated successfully!');
        setShowRewardModal({});
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while updating reward!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onShowHideRewardModal = (type: EventType) => {
    const newModalState = !showRewardModal[type];
    // Show/Hide reward modal
    setShowRewardModal(prevState => ({
      ...prevState,
      [type]: newModalState,
    }));

    // Disable reward when hide reward modal without doing 1st setup
    if (!newModalState && !rewardRule?.[type]) {
      setEnableRewards(prevState => ({
        ...prevState,
        [type]: false,
      }));
    }
  };

  const onToogleReward = (type: EventType) => {
    const newEventState = !enableRewards[type];
    setEnableRewards(prevState => ({
      ...prevState,
      [type]: !prevState[type],
    }));

    const rule = rewardRule?.[type];
    // Show Reward Modal at first time setup reward
    if (!rule) {
      setShowRewardModal(prevState => ({
        ...prevState,
        [type]: !prevState?.[type],
      }));
    } else {
      // Enable/Disable existing rewards immediately
      onUpdateRewardRule({ ...rule, isActive: newEventState });
    }
  };

  return (
    <Layout data-test-id="layout-engagement-settings" title="Engagement">
      <Section
        id="main-section"
        title="Engagement Rewards"
        subtitle="Create rewards to engage members at moments like sign-up and birthdays."
        data-test-id="section-reward-rule"
      >
        <div className={styles.wrapper}>
          <div className={styles.reward}>
            <InputToggle
              id="toggle-signup-reward"
              title="Sign Up Rewards"
              subtitle="When enabled, your members will receive a reward on enrollment."
              type="switch"
              onToggle={() => onToogleReward(EventType.SIGN_UP)}
              state={enableRewards[EventType.SIGN_UP] ? 'on' : 'off'}
            />
            {rewardRule?.[EventType.SIGN_UP] ? (
              <ToggleableInfoCard
                title={rewardRule?.[EventType.SIGN_UP]?.name}
                description={rewardRule?.[EventType.SIGN_UP]?.description}
                onAction={() => {
                  setShowRewardModal(prevState => ({
                    ...prevState,
                    [EventType.SIGN_UP]: !prevState?.SIGN_UP,
                  }));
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
              showModal={!!showRewardModal[EventType.SIGN_UP]}
              program={program}
              onHide={() => onShowHideRewardModal(EventType.SIGN_UP)}
              orgId={orgId}
              eventType={EventType.SIGN_UP}
              isEventBased={true}
              disableEdit={!enableRewards[EventType.SIGN_UP]}
            />
          </div>
          <div className={styles.reward}>
            {/* Birthday rewards */}
            <InputToggle
              id="toggle-birthday-reward"
              title="Birthday Rewards"
              subtitle="When enabled, your members will receive a reward on their birthday."
              type="switch"
              onToggle={() => onToogleReward(EventType.BIRTHDAY)}
              state={enableRewards[EventType.BIRTHDAY] ? 'on' : 'off'}
            />
            {rewardRule?.[EventType.BIRTHDAY] ? (
              <ToggleableInfoCard
                title={rewardRule?.[EventType.BIRTHDAY].name}
                description={rewardRule?.[EventType.BIRTHDAY].description}
                onAction={() => {
                  setShowRewardModal(prevState => ({
                    ...prevState,
                    [EventType.BIRTHDAY]: !prevState?.BIRTHDAY,
                  }));
                }}
              />
            ) : null}
            <RewardRuleModal
              selectedRule={rewardRule?.[EventType.BIRTHDAY]}
              onCreateAndUpdate={
                !rewardRule?.[EventType.BIRTHDAY]
                  ? onCreateRewardRule
                  : onUpdateRewardRule
              }
              allLocations={locations}
              showModal={!!showRewardModal[EventType.BIRTHDAY]}
              program={program}
              onHide={() => onShowHideRewardModal(EventType.BIRTHDAY)}
              orgId={orgId}
              eventType={EventType.BIRTHDAY}
              isEventBased={true}
              disableEdit={!enableRewards[EventType.BIRTHDAY]}
              expiryOptions={[
                'NO_EXPIRY',
                'BIRTHDAY_WEEK',
                'BIRTHDAY_MONTH',
                'BIRTHDAY_DATE',
                'SPECIFIC_DATE',
                'DATE_RANGE',
              ]}
            />
          </div>
        </div>
      </Section>
    </Layout>
  );
}
