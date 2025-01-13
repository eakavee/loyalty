import { NotificationToast } from '@oolio-group/design-ui-react';
import {
  PropsWithChildren,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from 'react';
import { type ToastMessage } from 'remix-toast';
import { ColorStates } from '@oolio-group/design-common';

interface ToasterProps extends PropsWithChildren {
  toastMessage?: ToastMessage;
  timeInSecond?: number;
}

export default function Toaster({
  toastMessage,
  timeInSecond = 3,
}: ToasterProps) {
  const [show, setShow] = useState(false);
  const style = useMemo(() => {
    if (toastMessage?.type == 'success') return ColorStates.positive;
    return ColorStates.negative;
  }, [toastMessage?.type]);

  const onClose = useCallback(() => {
    setShow(false);
  }, []);

  useEffect(() => {
    if (!toastMessage) return;
    setShow(true);
  }, [toastMessage]);

  if (!show) return null;
  return (
    <NotificationToast
      message={toastMessage?.message as string}
      show={show}
      style={style}
      timer={timeInSecond}
      onClose={onClose}
    />
  );
}
