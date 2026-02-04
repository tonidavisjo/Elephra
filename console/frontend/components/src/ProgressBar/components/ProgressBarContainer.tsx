import React from 'react';

import {useProgressBar} from '@elephra/components/ProgressBar';

import {Group} from '../../Group';

const ProgressBarContainer = ({children}: {children?: React.ReactNode}) => {
  const {isVertical} = useProgressBar();

  return (
    <Group justify="center" align="center" vertical={isVertical}>
      {children}
    </Group>
  );
};

export default ProgressBarContainer;
