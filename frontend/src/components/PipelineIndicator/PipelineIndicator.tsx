import React from 'react';
import { Steps } from 'antd';
import { BulbOutlined, ExperimentOutlined, RocketOutlined, CheckCircleOutlined } from '@ant-design/icons';
import type { PipelineStage } from '../../types';

interface PipelineIndicatorProps {
  currentStage: PipelineStage;
  size?: 'small' | 'default';
}

const STAGE_MAP: Record<PipelineStage, number> = {
  p1_ideation: 0,
  p2_hypothesis: 1,
  p3_mvp: 2,
  p4_productization: 3,
};

export const PipelineIndicator: React.FC<PipelineIndicatorProps> = ({
  currentStage,
  size = 'default',
}) => {
  const currentStep = STAGE_MAP[currentStage];

  const items = [
    {
      title: 'P1 Ideation',
      icon: <BulbOutlined />,
    },
    {
      title: 'P2 Hypothesis',
      icon: <ExperimentOutlined />,
    },
    {
      title: 'P3 MVP',
      icon: <RocketOutlined />,
    },
    {
      title: 'P4 Productization',
      icon: <CheckCircleOutlined />,
    },
  ];

  return (
    <Steps
      current={currentStep}
      size={size}
      items={items}
      style={{ marginBottom: 24 }}
    />
  );
};
