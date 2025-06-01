import {
  ButtonText,
  Empty,
  InputPhone,
  InputText,
  InputToggle,
  LoadingIndicator,
  MenuBar,
  Message,
  Pagination,
  ScreenFooter,
  Section,
  Select,
  SelectDate,
  SelectMultiple,
  showNotification,
} from '@oolio-group/design-ui-react';
import { COUNTRIES } from '@oolio-group/design-common';
import { Controller, useForm } from 'react-hook-form';
import {
  LoaderFunctionArgs,
  MetaFunction,
  useFetcher,
  useLoaderData,
  useNavigate,
  useRouteLoaderData,
  useRevalidator,
} from 'react-router';
import Layout from '~/components/Layout/AdminLayout';
import { Member } from '~/models/members';
import { processAuth } from '~/services/authentication.server';
import {
  getMemberActivity,
  getMemberAvailableRewards,
  getMemberById,
} from '~/services/members.server';
import schema from '~/schemas/members';
import { yupResolver } from '@hookform/resolvers/yup';
import { Key, useCallback, useEffect, useRef, useState } from 'react';
import styles from '~/styles/admin.member-details.module.css';
import { ActivityRow } from '~/components/ActivityRow/ActivityRow';
import { Activity } from '~/models/activity';
import { loader as adminLoader } from './admin';
import { ApiResponse, Program, RewardRule, Status } from '~/models';
import { getGroups } from '~/services/groups.server';
import ClientOnly from '~/components/ClientOnly/ClientOnly';
import { parsePhoneString } from '~/utils/phoneParser';

export const meta: MetaFunction = () => {
  return [{ title: 'Member Details' }];
};

enum TabType {
  DETAILS = 'DETAILS',
  LOYALTY = 'LOYALTY',
}

export const loader = async ({ request, params }: LoaderFunctionArgs) => {
  const { memberId = '' } = params;
  if (memberId.length === 0) return;
  const { org } = await processAuth(request);
  const member = await getMemberById(org.id, memberId);
  const availableRewards = await getMemberAvailableRewards(org.id, memberId);
  const groups = await getGroups(org.id);
  const groupOptions = groups?.reduce<{ value: string; label: string }[]>(
    (acc, group) => {
      if (group.id) {
        acc.push({
          value: group.id,
          label: group.name,
        });
      }
      return acc;
    },
    [],
  );
  const activityData = await getMemberActivity(org.id, memberId, '', 5);
  return {
    orgId: org.id,
    member,
    availableRewards,
    activityData,
    groupOptions,
  };
};

export default function MemberDetails() {
  const loaderData = useLoaderData<typeof loader>();
  const {
    orgId = '',
    member,
    availableRewards,
    activityData,
    groupOptions,
  } = loaderData || {};
  console.log(groupOptions);
  const { revalidate } = useRevalidator();
  const formRef = useRef<HTMLFormElement>(null);
  const [activeTab, setActiveTab] = useState(TabType.DETAILS);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const adminData = useRouteLoaderData<typeof adminLoader>('routes/admin');
  const program = (adminData?.program as Program) || ({} as Program);

  const activityFetcher = useFetcher();
  const [, setNextCursor] = useState(activityData?.nextCursor || '');
  const [, setSelectedGroups] = useState<string[]>([]);
  const navigate = useNavigate();
  const { data, ...fetcher } = useFetcher();

  useEffect(() => {
    if (member && member.groupIds) {
      setSelectedGroups(member.groupIds);
    }
  }, [member]);

  const defaultFormValues = member
    ? {
        ...member,
        // Ensure nested properties exist to prevent undefined errors
        balance: member.balance || { availableBalance: 0, lifeTimeBalance: 0 },
        preferredAddress: member.preferredAddress || {},
      }
    : ({} as Member);

  const { handleSubmit, control, formState, reset } = useForm<Member>({
    defaultValues: defaultFormValues,
    resolver: yupResolver(schema),
    mode: 'all',
  });

  useEffect(() => {
    if (member) {
      reset({
        ...member,
        balance: member.balance || { availableBalance: 0, lifeTimeBalance: 0 },
        preferredAddress: member.preferredAddress || {},
      });
    }
  }, [member, reset]);

  const [cursorHistory, setCursorHistory] = useState<string[]>(['']);
  const [currentCursorIndex, setCurrentCursorIndex] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [isLastPage, setIsLastPage] = useState(false);

  useEffect(() => {
    if (activityData) {
      setIsLastPage(activityData.nextCursor === '');
    }
  }, [activityData]);

  useEffect(() => {
    if (activityFetcher.data) {
      setIsLastPage(activityFetcher.data.nextCursor === '');
    }
  }, [activityFetcher.data]);

  useEffect(() => {
    if (isSubmitting && fetcher.state === 'idle') {
      // Submission completed
      const parsedData = data as ApiResponse;

      if (parsedData?.status === Status.BAD_REQUEST || data?.error) {
        // Error occurred
        showNotification({
          message:
            parsedData?.message ||
            data?.error ||
            data?.message ||
            'An error occurred while updating member!',
          type: 'toast',
          style: 'negative',
        });
      } else {
        // Success
        showNotification({
          message: 'Member updated successfully!',
          type: 'toast',
          style: 'positive',
        });
        revalidate();
      }

      setIsSubmitting(false);
    }
  }, [fetcher.state, data, isSubmitting, revalidate]);

  const getMessage = useCallback(
    (reward: RewardRule) => {
      if (!reward.pointsRequired) {
        return reward.name;
      }

      const term =
        reward.pointsRequired > 1
          ? program?.pluralTerm || 'points'
          : program?.singularTerm || 'point';

      return `${reward.name} (${reward.pointsRequired} ${term})`;
    },
    [program?.pluralTerm, program?.singularTerm],
  );

  const onUpdateMember = async (data: Member) => {
    try {
      if (!member) return;

      setIsSubmitting(true); // Add this line at the start
      let hasChanges = false;

      // Check for basic member data changes
      const basicMemberDataChanged =
        data.firstName !== member.firstName ||
        data.lastName !== member.lastName ||
        data.email !== member.email ||
        data.phone !== member.phone ||
        data.dob !== member.dob ||
        JSON.stringify(data.preferredAddress || {}) !==
          JSON.stringify(member.preferredAddress || {});

      if (basicMemberDataChanged) {
        const basicUpdateData = { ...data };

        fetcher.submit(basicUpdateData, {
          method: 'POST',
          action: `/admin/members/${data.id}/action/update?orgId=${orgId}`,
          encType: 'application/json',
        });
        hasChanges = true;
      }

      // Check for balance changes
      const dataBalance = data.balance?.availableBalance;
      const memberBalance = member.balance?.availableBalance;

      if (
        dataBalance !== undefined &&
        memberBalance !== undefined &&
        dataBalance !== memberBalance
      ) {
        const pointsDifference =
          Number(dataBalance) - Number(memberBalance || 0);

        fetcher.submit(
          { points: pointsDifference },
          {
            method: 'POST',
            action: `/admin/members/${data.id}/action/update/balance?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
        hasChanges = true;
      }

      // Check for enrollment changes
      if (data.enrolled !== member.enrolled) {
        fetcher.submit(
          {
            enrolledThrough: 'Loyalty App',
            enrolled: data.enrolled,
          },
          {
            method: 'POST',
            action: `/admin/members/${data.id}/action/enroll?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
        hasChanges = true;
      }

      // Check for group changes
      const currentGroups = member.groupIds || [];
      const newGroups = data.groupIds || [];

      const groupsToAssign = newGroups.filter(
        groupId => !currentGroups.includes(groupId),
      );
      const groupsToUnassign = currentGroups.filter(
        groupId => !newGroups.includes(groupId),
      );

      // Handle group assignments
      if (groupsToAssign.length > 0) {
        const assignData = {
          assignGroup: groupsToAssign.map(groupId => ({
            groupId,
            memberId: member.id,
          })),
          selectAll: false,
        };

        fetcher.submit(assignData, {
          method: 'POST',
          action: `/admin/member-group/action/extend?orgId=${orgId}`,
          encType: 'application/json',
        });
        hasChanges = true;
      }

      // Handle group unassignments
      if (groupsToUnassign.length > 0) {
        const unassignData = {
          assignGroup: groupsToUnassign.map(groupId => ({
            groupId,
            memberId: member.id,
          })),
          selectAll: false,
        };

        // Add a small delay to avoid race conditions
        if (groupsToAssign.length > 0) {
          setTimeout(() => {
            fetcher.submit(unassignData, {
              method: 'POST',
              action: `/admin/member-group/action/replace?orgId=${orgId}`,
              encType: 'application/json',
            });
          }, 500);
        } else {
          fetcher.submit(unassignData, {
            method: 'POST',
            action: `/admin/member-group/action/replace?orgId=${orgId}`,
            encType: 'application/json',
          });
        }
        hasChanges = true;
      }

      // Remove the success message and setMessage logic since it's now handled in useEffect
      if (!hasChanges) {
        setIsSubmitting(false); // Reset if no changes were made
      }
    } catch (error) {
      setIsSubmitting(false); // Reset on error
      showNotification({
        message: 'An error occurred while updating member!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onDeleteMember = () => {
    try {
      if (member) {
        setIsSubmitting(true);
        fetcher.submit(
          { id: member.id },
          {
            method: 'DELETE',
            action: `/admin/members/${member.id}/action/delete?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
        // Remove the immediate success notification - let useEffect handle it
        navigate(`/admin/members?orgId=${orgId}`);
      } else {
        showNotification({
          message: 'Cannot delete: Member information not found!',
          type: 'toast',
          style: 'negative',
        });
      }
    } catch (error) {
      setIsSubmitting(false);
      showNotification({
        message: 'An error occurred while deleting member!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onDelistMember = () => {
    try {
      if (member) {
        setIsSubmitting(true);
        fetcher.submit(
          { ...member, enrolled: false },
          {
            method: 'POST',
            action: `/admin/members/${member.id}/action/delist?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
        // Remove the immediate success notification - let useEffect handle it
        setActiveTab(TabType.DETAILS);
      }
    } catch (error) {
      setIsSubmitting(false);
      showNotification({
        message: 'An error occurred while delisting member!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  useEffect(() => {
    if (activityData) {
      setNextCursor(activityData.nextCursor || '');
      setIsLastPage(activityData.nextCursor === '');
    }
  }, [activityData]);

  const handleNextPage = useCallback(() => {
    if (isLastPage || activityFetcher.state === 'loading' || !member?.id)
      return;

    const currentData = activityFetcher.data || activityData;
    if (!currentData || !currentData.nextCursor) return;

    const newHistory = [
      ...cursorHistory.slice(0, currentCursorIndex + 1),
      currentData.nextCursor,
    ];
    setCursorHistory(newHistory);
    setCurrentCursorIndex(currentCursorIndex + 1);
    setCurrentPage(prev => prev + 1);

    activityFetcher.load(
      `/admin/members/${member.id}/action/get/activity?orgId=${orgId}&cursor=${currentData.nextCursor}`,
    );
  }, [
    activityFetcher,
    member?.id,
    cursorHistory,
    currentCursorIndex,
    isLastPage,
    activityData,
    orgId,
  ]);

  const handlePrevPage = useCallback(() => {
    if (currentPage <= 1 || activityFetcher.state === 'loading' || !member?.id)
      return;

    const prevIndex = currentCursorIndex - 1;
    if (prevIndex < 0) return;

    const prevCursor = cursorHistory[prevIndex];
    setCurrentCursorIndex(prevIndex);
    setCurrentPage(prev => prev - 1);

    activityFetcher.load(
      `/admin/members/${member.id}/action/get/activity?orgId=${orgId}&cursor=${prevCursor}`,
    );
  }, [
    activityFetcher,
    member?.id,
    currentPage,
    cursorHistory,
    currentCursorIndex,
    orgId,
  ]);

  const currentActivityData =
    activityFetcher.data?.items || activityData?.items || [];

  // If data is still loading or unavailable, show loading state
  if (!member) {
    return (
      <Layout title="Member Details">
        <Section id="loading-section" layoutWidth="full">
          <LoadingIndicator />
        </Section>
      </Layout>
    );
  }

  return (
    <Layout
      data-test-id="layout-member-details"
      title="Member Details"
      footer={
        <ScreenFooter
          rhs={
            <ButtonText
              label="Save"
              buttonStyle="positive"
              type="button"
              disabled={!formState.isValid}
              loading={isSubmitting}
              data-test-id="btn-member-save"
              onClick={() => formRef.current?.requestSubmit()}
            />
          }
          lhs={
            <ButtonText
              label={
                activeTab === TabType.DETAILS
                  ? 'Delete Member'
                  : 'Delist Member'
              }
              buttonStyle="negative"
              type="button"
              data-test-id="btn-member-delete"
              onClick={
                activeTab === TabType.DETAILS
                  ? () => onDeleteMember()
                  : () => onDelistMember()
              }
            />
          }
        />
      }
    >
      <ClientOnly>
        <Section id="members-section" layoutWidth="full">
          <MenuBar
            id="customer-details-switcher"
            tabs={[
              {
                id: 'tab-1',
                label: 'Details',
                active: activeTab === TabType.DETAILS,
                onClick: () => setActiveTab(TabType.DETAILS),
              },
              ...(member.enrolled
                ? [
                    {
                      id: 'tab-2',
                      label: 'Loyalty',
                      active: activeTab === TabType.LOYALTY,
                      onClick: () => setActiveTab(TabType.LOYALTY),
                    },
                  ]
                : []),
            ]}
          />
        </Section>
        <div className={styles.detailsSection}>
          {activeTab === TabType.DETAILS && (
            <Section
              id="members-details"
              title="Customer Details"
              layoutWidth="small"
            >
              <form onSubmit={handleSubmit(onUpdateMember)} ref={formRef}>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="firstName"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="First Name"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter name..."
                      />
                    )}
                  />
                  <Controller
                    name="lastName"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Last Name"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter name..."
                      />
                    )}
                  />
                </div>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="phone"
                    control={control}
                    render={({ field, fieldState }) => {
                      // Parse the phone string if it exists
                      const phoneValue = parsePhoneString(field.value || '');
                      return (
                        <InputPhone
                          title="Phone"
                          errorMessage={fieldState.error?.message}
                          containerStyles="inputHalf"
                          placeholder="Enter phone..."
                          value={phoneValue}
                          onChange={newPhoneValue => {
                            // Handle different scenarios
                            if (newPhoneValue && newPhoneValue.country) {
                              if (
                                newPhoneValue.phoneNumber &&
                                newPhoneValue.phoneNumber.trim()
                              ) {
                                // Both country and phone number exist
                                const combinedPhone = `${newPhoneValue.country.callingCode} ${newPhoneValue.phoneNumber}`;
                                field.onChange(combinedPhone);
                              } else {
                                // Only country exists (no phone number) - set to empty string
                                // This ensures the field is considered empty when cleared
                                field.onChange('');
                              }
                            } else {
                              // No country or phone value
                              field.onChange('');
                            }
                          }}
                        />
                      );
                    }}
                  />
                  <Controller
                    name="email"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Email"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter name..."
                      />
                    )}
                  />
                </div>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="code"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Code"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        disabled
                      />
                    )}
                  />
                  <Controller
                    name="dob"
                    control={control}
                    render={({ field, fieldState }) => (
                      <SelectDate
                        id="customer-dob"
                        {...field}
                        value={field?.value ? new Date(field.value) : undefined}
                        onChange={date => {
                          const epochTime = date ? date.getTime() : null;
                          field.onChange(epochTime);
                        }}
                        title="Birthday"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter birthday..."
                      />
                    )}
                  />
                </div>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="preferredAddress.line1"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Line 1"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter Line 1..."
                        value={field.value || ''}
                      />
                    )}
                  />
                  <Controller
                    name="preferredAddress.line2"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Line 2"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter Line 2..."
                        value={field.value || ''}
                      />
                    )}
                  />
                </div>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="preferredAddress.city"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="City"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter City..."
                        value={field.value || ''}
                      />
                    )}
                  />
                  <Controller
                    name="preferredAddress.state"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="State"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter State..."
                        value={field.value || ''}
                      />
                    )}
                  />
                </div>
                <div data-test-id="input-program-name" className="formRow">
                  <Controller
                    name="preferredAddress.postalCode"
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        title="Postal Code"
                        errorMessage={fieldState.error?.message}
                        containerStyles="inputHalf"
                        placeholder="Enter Postal Code..."
                        value={field.value || ''}
                      />
                    )}
                  />
                  <Controller
                    name="preferredAddress.country"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Select
                        id="select-country"
                        title="Select Country"
                        containerStyles="inputHalf"
                        placeholder="Select country..."
                        options={COUNTRIES.map(country => ({
                          value: country.code,
                          label: country.name,
                        }))}
                        {...field}
                        errorMessage={fieldState.error?.message}
                      />
                    )}
                  />
                </div>
                <div className="formRow">
                  <Controller
                    name="groupIds"
                    control={control}
                    render={({ field, fieldState }) => (
                      <SelectMultiple
                        id="select-groups"
                        containerStyles="inputFluid"
                        options={groupOptions || []}
                        selectedOptions={field.value || []}
                        onChange={values => {
                          field.onChange(values);
                          setSelectedGroups(values as string[]);
                        }}
                        placeholder="Select groups..."
                        searchable={true}
                        display="chips"
                        title="Select Groups"
                        errorMessage={fieldState.error?.message}
                      />
                    )}
                  />
                </div>
                {!member.enrolled && (
                  <div className="formRow">
                    <Controller
                      name="enrolled"
                      control={control}
                      render={({ field }) => (
                        <InputToggle
                          id="customer-enrolled"
                          state={field.value ? 'on' : 'off'}
                          subtitle="When enabled, customers are enrolled to your loyalty program allowing them to earn points and redeem rewards."
                          type={'switch'}
                          onToggle={() => field.onChange(!field.value)}
                          title="Enrol to Loyalty Program"
                        />
                      )}
                    />
                  </div>
                )}
              </form>
            </Section>
          )}
          {member.enrolled && activeTab === TabType.LOYALTY && (
            <>
              <Section
                id="members-loyalty"
                title="Loyalty Details"
                layoutWidth="small"
              >
                <form onSubmit={handleSubmit(onUpdateMember)} ref={formRef}>
                  <div data-test-id="input-program-name" className="formRow">
                    <Controller
                      name="balance.availableBalance"
                      control={control}
                      render={({ field, fieldState }) => (
                        <InputText
                          {...field}
                          value={
                            field.value === undefined || isNaN(field.value)
                              ? ''
                              : String(field.value)
                          }
                          numericOnly
                          title="Available Balance"
                          errorMessage={fieldState.error?.message}
                          containerStyles="inputHalf"
                          placeholder="Enter balance..."
                        />
                      )}
                    />
                    <Controller
                      name="balance.lifeTimeBalance"
                      control={control}
                      render={({ field, fieldState }) => (
                        <InputText
                          {...field}
                          value={
                            field.value !== undefined
                              ? String(field.value)
                              : '0'
                          }
                          title="Lifetime Balance"
                          disabled
                          errorMessage={fieldState.error?.message}
                          containerStyles="inputHalf"
                        />
                      )}
                    />
                  </div>
                  <div data-test-id="input-program-name" className="formRow">
                    <Controller
                      name="enrolledAt"
                      control={control}
                      render={({ field, fieldState }) => (
                        <InputText
                          {...field}
                          value={
                            field.value
                              ? new Date(field.value).toDateString()
                              : ''
                          }
                          title="Enrolled At"
                          disabled
                          errorMessage={fieldState.error?.message}
                          containerStyles="inputHalf"
                          placeholder="Enter balance..."
                        />
                      )}
                    />
                    <Controller
                      name="enrolledThrough"
                      control={control}
                      render={({ field, fieldState }) => (
                        <InputText
                          {...field}
                          title="Enrolled Through"
                          disabled
                          errorMessage={fieldState.error?.message}
                          containerStyles="inputHalf"
                          value={field.value || ''}
                        />
                      )}
                    />
                  </div>
                </form>
                <div data-test-id="input-program-name" className="formRow">
                  <Message
                    id="marketingEmails"
                    message={
                      member.preferences?.marketingEmails
                        ? 'Subscribed to Marketing Emails'
                        : 'Unsubscribed from Emails'
                    }
                    icon={
                      member.preferences?.marketingEmails ? 'check' : 'multiply'
                    }
                    type={
                      member.preferences?.marketingEmails
                        ? 'positive'
                        : 'negative'
                    }
                    containerStyles={styles.marketingRow}
                  />
                </div>
              </Section>
              <Section
                id="members-rewards"
                title="Available Rewards"
                layoutWidth="small"
              >
                {availableRewards?.availableRewards &&
                availableRewards.availableRewards.length > 0 ? (
                  availableRewards.availableRewards.map((reward, index) => (
                    <Message
                      key={index}
                      id={index.toString()}
                      message={getMessage(reward)}
                      icon="star"
                      type="neutral"
                      containerStyles={styles.rewardRow}
                    />
                  ))
                ) : (
                  <Empty
                    label="No Available Rewards"
                    containerStyles={styles.empty}
                  />
                )}
              </Section>
              <Section
                id="members-activity"
                title="Loyalty Activity"
                layoutWidth="small"
              >
                <div
                  data-test-id="th-name"
                  className="tableHeader"
                  style={{
                    gridTemplateColumns: '1fr 34px repeat(2, 34px)',
                  }}
                >
                  <p data-test-id="p-name" className="tableHeaderText">
                    Activity
                  </p>
                  <p data-test-id="p-description" className="tableHeaderText">
                    Date
                  </p>
                </div>
                {currentActivityData?.length > 0 ? (
                  <>
                    {currentActivityData.map(
                      (log: Activity, i: Key | null | undefined) => (
                        <ActivityRow key={i} activity={log} program={program} />
                      ),
                    )}

                    <div className={styles.paginationContainer}>
                      <Pagination
                        onClickPrev={handlePrevPage}
                        onClickNext={handleNextPage}
                        disableNext={
                          isLastPage || activityFetcher.state === 'loading'
                        }
                        disablePrev={
                          currentPage <= 1 ||
                          activityFetcher.state === 'loading'
                        }
                      />
                    </div>
                  </>
                ) : (
                  <Empty label="No activity found for this member." />
                )}
              </Section>
            </>
          )}
        </div>
      </ClientOnly>
    </Layout>
  );
}
