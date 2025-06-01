import * as Popover from '@radix-ui/react-popover';
import React, { useState } from 'react';
import styles from './style.module.css';
import { Icon } from '@oolio-group/design-ui-react';
import { BULK_CHANGE_ID } from '../../constants/common';

interface Actions {
  id: string;
  label: string;
  onPress?: (id: string) => void;
}

export interface MenuButtonProps {
  onClick?: (id: BULK_CHANGE_ID) => void;
  actions?: Actions[];
  actionIcon?: string;
  children?: React.ReactNode;
}

export const MenuButton: React.FC<MenuButtonProps> = ({
  onClick,
  actions,
  actionIcon,
  children,
}) => {
  const [isPopover, setOpenPopover] = useState<boolean | null>(null);

  return (
    <Popover.Root
      open={!!isPopover}
      onOpenChange={open => setOpenPopover(open)}
    >
      <Popover.Trigger asChild>
        <div className={styles.icon}>{children}</div>
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          asChild
          sideOffset={6}
          sticky="always"
          collisionPadding={{ left: 8, right: 8 }}
        >
          <div className={styles.actions}>
            {actions?.map((action, i) => (
              <button
                type="button"
                id={action.id}
                key={`action-${i}`}
                className={styles.action}
                onClick={e => {
                  e.stopPropagation();
                  setOpenPopover(null);
                  action.onPress?.(action.id);
                  onClick?.(action.id as BULK_CHANGE_ID);
                }}
              >
                <p>{action.label}</p>
                <Icon name={actionIcon} color="var(--positive)" />
              </button>
            ))}
            <Popover.Arrow width={24} height={10} className={styles.arrow} />
          </div>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
};
