'use client';

import { SegmentControl, SegmentTab } from '@oolio-group/design-ui-react';
import {
  Children,
  isValidElement,
  ReactElement,
  ReactNode,
  useMemo,
  useState,
} from 'react';
import styles from './TabControl.module.css';

interface Props {
  id: string;
  children: ReactElement<TabProps> | Array<ReactElement<TabProps>>;
}

export const TabControl = ({ id, children }: Props) => {
  const allTabs = Children.toArray(children).filter(child => {
    return isValidElement(child);
  }) as Array<ReactElement<TabProps>>;
  const controlTabs: Array<SegmentTab> = allTabs.map(tab => ({
    label: tab.props.label,
    value: tab.props.id,
    badge: tab.props.badge,
  }));
  // active first tab
  const [activeTab, setActiveTab] = useState(allTabs[0]?.props.id || '');

  const TabContent = useMemo(() => {
    return allTabs.find(tab => tab.props.id === activeTab);
  }, [allTabs, activeTab]);

  return (
    <div>
      <SegmentControl
        id={id}
        tabs={controlTabs}
        selectedTab={activeTab}
        onClick={v => setActiveTab(v)}
        containerStyles={styles.segments}
      />
      {TabContent}
    </div>
  );
};

interface TabProps {
  id: string;
  label: string;
  badge?: boolean;
  children: ReactNode;
}

export const Tab = ({ children }: TabProps) => {
  return children;
};
