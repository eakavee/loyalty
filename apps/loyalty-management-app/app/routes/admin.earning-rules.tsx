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
import { processAuth } from '~/services/authentication.server';
import { getEarningRule } from '~/services/earning-rules.server';
import styles from '~/styles/admin.earning-rules.module.css';
import { loader as adminLoader } from './admin';
import { ApplicableItem, EarningRule } from '~/models/earning-rules';
import { ApiResponse, Status } from '~/models/common';
import EarningRuleModal from '~/components/Modals/EarningRule/EarningRuleModal';
import { Location } from '~/models/locations';
import { Product } from '~/models/products';
import { transformData } from '~/utils/common';
import { Program } from '~/models/program';

export const meta: MetaFunction = () => {
  return [{ title: 'Earning Rules' }];
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);
  const earningRule = await getEarningRule(org.id);
  return {
    earningRule: earningRule?.items,
    cursor: earningRule?.nextCursor,
  };
};

export default function EarningRulesSettings() {
  const { earningRule } = useLoaderData<typeof loader>();
  const [selectedRule, setSelectedRule] = useState<EarningRule>();
  const [showRuleModal, setShowRuleModal] = useState(false);
  const fetcher = useFetcher();
  const locations = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.locations as Location[];
  const products = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.products as Product[];
  const program = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.program as Program;
  const [openRuleId, setOpenRuleId] = useState<string>('');
  const [message, setMessage] = useState<string>('');

  const toggleAccordion = (ruleId: string) => {
    setOpenRuleId(openRuleId === ruleId ? '' : ruleId);
  };

  useEffect(() => {
    if ((fetcher.data as ApiResponse)?.status === Status.BAD_REQUEST) {
      (fetcher.data as ApiResponse)?.errors?.map(err => {
        showNotification({
          message: err.message,
          type: 'toast',
          style: 'negative',
        });
      });
    } else if (fetcher.data && !(fetcher.data as ApiResponse)?.status) {
      showNotification({
        message: message,
        type: 'toast',
        style: 'positive',
      });
    }
  }, [fetcher.data, message]);

  const transformedLocationData = transformData(
    locations,
    'name',
    'posLocationId',
  );
  const transformedProductData = transformData(products, 'name', 'posId');

  const onDeleteEarningRule = (data: EarningRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'DELETE',
        action: `/admin/earning-rules/${data.id}/action/delete`,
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

  const onCreateEarningRule = (data: EarningRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'POST',
        action: '/admin/earning-rules/action/create',
      });
      if (fetcher.state === 'idle') {
        setMessage('Earning rule created successfully!');
        setShowRuleModal(false);
        setSelectedRule(undefined);
      }
    } catch (error) {
      showNotification({
        message: 'An error occurred while creating earning rule!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const onUpdateEarningRule = (data: EarningRule) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    try {
      fetcher.submit(formData, {
        method: 'PUT',
        action: `/admin/earning-rules/${data.id}/action/update`,
      });
      if (fetcher.state === 'idle') {
        setMessage('Earning rule updated successfully!');
        setShowRuleModal(false);
        setSelectedRule(undefined);
      }
    } catch (error) {
      showNotification({
        message: 'Error updating earning rule!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const isDeleteDisabled: boolean = earningRule?.length === 1;

  const showEarningRuleModal = () => {
    setSelectedRule(undefined);
    setShowRuleModal(prev => !prev);
  };

  const productName = (refId: string): string | undefined => {
    const foundProduct = products.find(product => product.posId === refId);
    return foundProduct ? foundProduct.name : undefined;
  };

  return (
    <Layout data-test-id="layout-earning-rules" title="Earning Rules">
      <Section
        id="main-section"
        title="Earning Rules"
        subtitle="Configure rules on how and when a member can accrue points."
        layoutWidth="medium"
        data-test-id="section-earning-rule"
      >
        <div data-test-id="th-name" className="tableHeader">
          <p data-test-id="p-name" className="tableHeaderText">
            Name
          </p>
        </div>
        {earningRule?.map(rule => (
          <>
            <div
              key={rule.id}
              className="tableRow"
              style={{
                gridTemplateColumns: (rule?.payload as ApplicableItem)
                  ?.applicableItems?.length
                  ? '20px 1fr repeat(2, 34px)'
                  : '1fr repeat(2, 34px)',
              }}
              onClick={() => toggleAccordion(rule.id || '')}
              data-test-id="tr-earning-rules"
            >
              {(rule?.payload as ApplicableItem)?.applicableItems?.length && (
                <div className="disclosure">
                  <Icon
                    name={`angle-${openRuleId === rule.id ? 'up' : 'right'}`}
                    color="var(--text)"
                    data-test-id="icon-accordian"
                  />
                </div>
              )}
              <p data-test-id="p-earning-rule-name">{rule.name}</p>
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
                  data-test-id="btn-edit-earning-rule"
                />
                <ButtonIcon
                  icon="trash-alt"
                  size={34}
                  buttonStyle="negativeLight"
                  disabled={isDeleteDisabled}
                  onClick={() => {
                    onDeleteEarningRule(rule);
                  }}
                  data-test-id="btn-delete-earning-rule"
                />
              </div>
            </div>
            {openRuleId === rule.id && (
              <div className={styles.earnableItemContainer}>
                {(rule?.payload as ApplicableItem)?.applicableItems?.map(
                  item => (
                    <div
                      key={item.refId}
                      className="tableRow"
                      style={{
                        gridTemplateColumns: '30px 1fr',
                      }}
                    >
                      <Icon name="corner-down-right-alt" color="var(--grey4)" />
                      <p data-test-id="p-earnable-item-name">
                        {`${productName(item.refId)} (${item.pointsEarned}
                         points/purchase)`}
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
          data-test-id="btn-add-earning-rule"
          containerStyles={styles.btnAdd}
        />
        <EarningRuleModal
          selectedRule={selectedRule}
          onCreateAndUpdate={
            !selectedRule ? onCreateEarningRule : onUpdateEarningRule
          }
          allLocations={transformedLocationData}
          allProducts={transformedProductData}
          program={program}
          showModal={showRuleModal}
          onHide={showEarningRuleModal}
        />
      </Section>
    </Layout>
  );
}
