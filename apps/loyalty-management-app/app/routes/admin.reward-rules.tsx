/* eslint-disable jsx-a11y/no-static-element-interactions */
/* eslint-disable jsx-a11y/click-events-have-key-events */
import {
  ButtonIcon,
  Icon,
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
import { Location } from '~/models/locations';
import { Product } from '~/models/products';
import { ApplicableItemPayload, RewardRule } from '~/models/reward-rules';
import { processAuth } from '~/services/authentication.server';
import { getRewardRule } from '~/services/reward-rules.server';
import { loader as adminLoader } from './admin';
import styles from '~/styles/admin.earning-rules.module.css';
import RewardRuleModal from '~/components/Modals/RewardRule/RewardRuleModal';
import { transformData } from '~/utils/common';
import { ApiResponse, Status } from '~/models/common';
import { Program } from '~/models/program';

export const meta: MetaFunction = () => {
  return [{ title: 'Reward Rules' }];
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);
  const rewardRule = await getRewardRule(org.id);
  return {
    rewardRule: rewardRule?.items,
  };
};

export default function RewardRulesSettings() {
  const { rewardRule } = useLoaderData<typeof loader>();
  const [openRuleId, setOpenRuleId] = useState<string>('');
  const [selectedRule, setSelectedRule] = useState<RewardRule>();
  const [showRuleModal, setShowRuleModal] = useState(false);
  const fetcher = useFetcher();
  const locations = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.locations as Location[];
  const products = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.products as Product[];
  const program = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.program as Program;
  const toggleAccordion = (ruleId: string) => {
    setOpenRuleId(openRuleId === ruleId ? '' : ruleId);
  };
  const [message, setMessage] = useState<string>('');

  useEffect(() => {
    if ((fetcher.data as ApiResponse)?.status === Status.BAD_REQUEST) {
      (fetcher.data as ApiResponse)?.errors?.map(err => {
        showNotification({
          message: err.message,
          type: 'toast',
          style: 'negative',
        });
      });
    } else if (
      // null case handles the case for delete
      fetcher.data === null ||
      (fetcher.data && !(fetcher.data as ApiResponse)?.status)
    ) {
      showNotification({
        message: message,
        type: 'toast',
        style: 'positive',
      });
    }
  }, [fetcher.data, message]);

  const productName = (refId: string): string | undefined => {
    const foundProduct = products.find(product => product.posId === refId);
    return foundProduct ? foundProduct.name : 'Product Label';
  };

  const isDeleteDisabled: boolean = rewardRule?.length === 1;
  const transformedLocationData = transformData(
    locations,
    'name',
    'posLocationId',
  );
  const transformedProductData = transformData(products, 'name', 'posId');
  const onDeleteEarningRule = (data: RewardRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'DELETE',
        action: `/admin/reward-rules/${data.id}/action/delete`,
      });
      if (fetcher.state === 'idle') {
        setMessage('Earning rule deleted successfully!');
      }
    } catch (error) {
      showNotification({
        message: 'Error deleting earning rule!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onCreateRewardRule = (data: RewardRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'POST',
        action: '/admin/reward-rules/action/create',
      });
      if (fetcher.state === 'idle') {
        setMessage('Reward rule created successfully!');
        setShowRuleModal(false);
        setSelectedRule(undefined);
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while creating reward rule!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onUpdateRewardRule = (data: RewardRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'PUT',
        action: `/admin/reward-rules/${data.id}/action/update`,
      });
      if (fetcher.state === 'idle') {
        setMessage('Reward rule updated successfully!');
        setShowRuleModal(false);
        setSelectedRule(undefined);
      }
    } catch (error) {
      showNotification({
        message: 'Error updating reward rule',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const showRewardRuleModal = () => {
    setSelectedRule(undefined);
    setShowRuleModal(prev => !prev);
  };

  return (
    <Layout data-test-id="layout-reward-rules" title="Reward Rules">
      <Section
        id="main-section"
        title="Reward Rules"
        subtitle="Create benefits and incentives for members in exchange for accumulated points to encourage engagement."
        layoutWidth="medium"
        data-test-id="section-reward-rule"
      >
        <div data-test-id="th-name" className="tableHeader">
          <p data-test-id="p-name" className="tableHeaderText">
            Name
          </p>
        </div>
        {rewardRule?.map(rule => (
          <>
            <div
              key={rule.id}
              className="tableRow"
              style={{
                gridTemplateColumns: (rule?.payload as ApplicableItemPayload)
                  ?.applicableItems?.length
                  ? '20px 1fr repeat(2, 34px)'
                  : '1fr repeat(2, 34px)',
              }}
              onClick={() => toggleAccordion(rule.id || '')}
              data-test-id="tr-reward-rules"
            >
              {(rule?.payload as ApplicableItemPayload)?.applicableItems
                ?.length && (
                <div className="disclosure">
                  <Icon
                    name={`angle-${openRuleId === rule.id ? 'up' : 'right'}`}
                    color="var(--text)"
                    data-test-id="icon-accordian"
                  />
                </div>
              )}
              <p data-test-id="p-reward-rule-name">{rule.name}</p>
              <div
                data-test-id="action-buttons"
                className={styles.actionButtons}
              >
                <ButtonIcon
                  icon="pen"
                  size={34}
                  buttonStyle="neutralLight"
                  onClick={() => {
                    setSelectedRule(rule);
                    setShowRuleModal(prevState => !prevState);
                  }}
                  data-test-id="btn-edit-reward-rule"
                />
                <ButtonIcon
                  icon="trash-alt"
                  size={34}
                  buttonStyle="negativeLight"
                  disabled={isDeleteDisabled}
                  onClick={() => {
                    onDeleteEarningRule(rule);
                  }}
                  data-test-id="btn-delete-reward-rule"
                />
              </div>
            </div>
            {openRuleId === rule.id && (
              <div className={styles.earnableItemContainer}>
                {(rule?.payload as ApplicableItemPayload)?.applicableItems?.map(
                  item => (
                    <div
                      key={item.refId}
                      className="tableRow"
                      style={{
                        gridTemplateColumns: '30px 1fr',
                      }}
                    >
                      <Icon name="corner-down-right-alt" color="var(--grey4)" />
                      <p data-test-id="p-redeemable-item-name">
                        {`${productName(item.refId)}`}
                      </p>
                    </div>
                  ),
                )}
              </div>
            )}
          </>
        ))}
        <ButtonIcon
          icon="plus"
          size={34}
          buttonStyle="positive"
          onClick={() => {
            setShowRuleModal(prevState => !prevState);
          }}
          containerStyles={styles.btnAdd}
          data-test-id="btn-add-reward-rule"
        />
        <RewardRuleModal
          selectedRule={selectedRule}
          onCreateAndUpdate={
            !selectedRule ? onCreateRewardRule : onUpdateRewardRule
          }
          allLocations={transformedLocationData}
          allProducts={transformedProductData}
          showModal={showRuleModal}
          program={program}
          onHide={showRewardRuleModal}
        />
      </Section>
    </Layout>
  );
}
