import { LoadingSkeleton } from '@oolio-group/design-ui-react';
import React from 'react';

interface LoadingWrapperProps {
  loading: boolean;
  width: number;
  height: number;
  children: React.ReactNode;
}

const Loading: React.FC<LoadingWrapperProps> = ({
  loading,
  width,
  height,
  children,
}) => {
  if (loading) {
    return <LoadingSkeleton width={width} height={height} loading />;
  }

  return <>{children}</>;
};

export default Loading;
