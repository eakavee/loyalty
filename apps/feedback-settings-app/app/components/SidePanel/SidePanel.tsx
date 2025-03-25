/* eslint-disable react/prop-types */
import {
  Icon,
  SegmentControl,
  SegmentTab,
  Order as OrderDetail,
  OrderProps,
  Timeline,
} from '@oolio-group/design-ui-react';
import styles from './SidePanel.module.css';
import { Feedback } from '~/types/feedback';
import { useCallback, useMemo, useState } from 'react';
import { convertCentsToPrice, formatDate } from '~/helpers';

interface Props {
  open: boolean;
  feedback?: Feedback;
  onClose: () => void;
}

enum FeedbackDetailTab {
  DETAIL = 'DETAIL',
  ORDER = 'ORDER',
  CHAT = 'CHAT',
}

const AllOptions: SegmentTab[] = [
  { label: 'Details', value: FeedbackDetailTab.DETAIL },
  { label: 'Order', value: FeedbackDetailTab.ORDER },
  { label: 'Chat', value: FeedbackDetailTab.CHAT },
];
const RowItem: React.FC<{ label: string; value?: string }> = ({
  label,
  value,
}) => {
  if (!value) {
    return null;
  }
  return (
    <div className={styles.row}>
      <h2>{label}</h2>
      <p>{value}</p>
    </div>
  );
};

interface ProgressDotsProps {
  total?: number;
  active: number;
}

const ProgressDots: React.FC<ProgressDotsProps> = ({ total = 5, active }) => {
  return (
    <div className={styles.progressDots}>
      {Array.from({ length: total }).map((_, index) => (
        <div
          key={index}
          className={`${styles.dot} ${index < active ? styles.active : ''}`}
        />
      ))}
    </div>
  );
};

export function SidePanel({ open, feedback, onClose }: Props) {
  const [selectedTab, setSelectedTab] = useState(FeedbackDetailTab.DETAIL);

  const onChangeTab = useCallback(
    (value: string) => setSelectedTab(value as FeedbackDetailTab),
    [],
  );
  const { data = [] } = feedback || {};
  const orderData = feedback?.order;

  const customerPhone = orderData?.consumer?.phone;
  const customerEmail = orderData?.consumer?.email;

  const feedbackOptions = useMemo(() => {
    return AllOptions.filter(option => {
      if (option.value === FeedbackDetailTab.ORDER) {
        return orderData;
      }
      return true;
    });
  }, [orderData]);

  const feedbackScoreInt = parseInt(feedback?.score as string);

  const feedbackDetail = useMemo(() => {
    return (
      <div>
        <div className={styles.section}>
          <h1>Feedback</h1>
          <RowItem label="Overall" value={feedback?.summary} />
          <RowItem label="NPS Score" value={feedback?.score} />
        </div>
        <div className={styles.section}>
          <h1>Customer Details</h1>
          <RowItem label="Name" value={feedback?.customer_name} />
          <RowItem label="Phone" value={customerPhone} />
          <RowItem label="Email" value={customerEmail} />
        </div>
        <div className={styles.section}>
          <h1>Order Details</h1>
          <RowItem label="Order ID" value={orderData?.posDisplayId} />
          <RowItem
            label="Order Time"
            value={formatDate(orderData?.createdAt as string)}
          />
          <RowItem label="Order Type" value={orderData?.type} />
        </div>
      </div>
    );
  }, [
    customerEmail,
    customerPhone,
    feedback?.customer_name,
    feedback?.score,
    feedback?.summary,
    orderData?.createdAt,
    orderData?.posDisplayId,
    orderData?.type,
  ]);

  const orderDetail = useMemo(() => {
    if (!orderData) return null;
    return (
      <OrderDetail
        id="order-detail"
        order={orderData as OrderProps['order']}
        total={{
          label: 'Total',
          amount: convertCentsToPrice(orderData.totalAfterSurcounts as number),
        }}
        subtotal={convertCentsToPrice(orderData.totalBeforeSurcounts as number)}
      />
    );
  }, [orderData]);

  const chatDetail = useMemo(() => {
    const items = data
      .filter(item => item.question && item.selections?.length)
      .map(item => {
        const { question, selections, response_at } = item;
        const responses = selections.join(', ');
        const repliedAt = response_at ? formatDate(response_at) : '';
        return {
          title: `Q: ${question}`,
          subtitle: responses,
          ...(repliedAt && { description: repliedAt }),
        };
      });
    items.push({
      title: 'Customer Review',
      subtitle: feedback?.feedback_text as string,
      description: formatDate(feedback?.feedback_end as string),
    });
    return <Timeline items={items} />;
  }, [data, feedback?.feedback_end, feedback?.feedback_text]);

  if (!open || !feedback) return null;

  return (
    <dialog open={open}>
      <div className={styles.overlay}>
        <div className={styles.panel}>
          <div className={styles.header}>
            <button className={styles.closeButton} onClick={onClose}>
              <Icon name="times" size={20} color="var(--text)" />
            </button>
            <div className={styles.title}>
              <h2 className={styles.customerName}>{feedback.customer_name}</h2>
              <p className={styles.date}>
                {formatDate(feedback.feedback_start)}
              </p>
              <ProgressDots active={feedbackScoreInt} />
            </div>
          </div>
          <div className={styles.content}>
            <SegmentControl
              id="segments-order-details"
              tabs={feedbackOptions}
              selectedTab={selectedTab}
              onClick={onChangeTab}
              containerStyles={styles.segments}
            />
            <div className={styles.info}>
              {selectedTab === FeedbackDetailTab.DETAIL && feedbackDetail}
              {selectedTab === FeedbackDetailTab.ORDER && orderDetail}
              {selectedTab === FeedbackDetailTab.CHAT && chatDetail}
            </div>
          </div>
        </div>
      </div>
    </dialog>
  );
}
