import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Form,
  Select,
  Input,
  Button,
  Alert,
  Timeline,
  Tag,
  Space,
  Typography,
  Divider,
} from 'antd';
import { SendOutlined } from '@ant-design/icons';
import { decisionsApi } from '../../services/api';
import type { Decision, DecisionType, CreateDecisionRequest } from '../../types';

const { Text, Title } = Typography;
const { TextArea } = Input;

interface DecisionPanelProps {
  experimentId: string;
  decisions: Decision[];
  onDecisionRecorded?: (decision: Decision) => void;
  hasSuccessCriteriaMet?: boolean;
}

const decisionOptions: { value: DecisionType; label: string; color: string }[] = [
  { value: 'stop', label: 'Stop', color: 'red' },
  { value: 'continue', label: 'Continue', color: 'blue' },
  { value: 'standardize', label: 'Standardize', color: 'green' },
  { value: 'productize', label: 'Productize', color: 'purple' },
];

export function DecisionPanel({
  experimentId,
  decisions,
  onDecisionRecorded,
  hasSuccessCriteriaMet = false,
}: DecisionPanelProps) {
  const queryClient = useQueryClient();
  const [decisionType, setDecisionType] = useState<DecisionType>('continue');
  const [rationale, setRationale] = useState('');
  const [showWarning, setShowWarning] = useState(false);

  const createMutation = useMutation({
    mutationFn: (data: CreateDecisionRequest) => decisionsApi.create(experimentId, data),
    onSuccess: (newDecision) => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      onDecisionRecorded?.(newDecision);
      setRationale('');
      setShowWarning(false);
    },
  });

  const handleSubmit = () => {
    if (!rationale.trim()) {
      return;
    }

    // Show warning if recording standardize/productize without success criteria met
    if ((decisionType === 'standardize' || decisionType === 'productize') && !hasSuccessCriteriaMet) {
      if (!showWarning) {
        setShowWarning(true);
        return;
      }
    }

    createMutation.mutate({ decision_type: decisionType, rationale: rationale.trim() });
  };

  const handleDecisionTypeChange = (type: DecisionType) => {
    setDecisionType(type);
    setShowWarning(false);
  };

  return (
    <Card title="Record Decision" style={{ marginBottom: 20 }}>
      <Form layout="vertical" onFinish={handleSubmit}>
        <Form.Item label="Decision Type">
          <Select
            value={decisionType}
            onChange={handleDecisionTypeChange}
            options={decisionOptions.map((opt) => ({
              value: opt.value,
              label: (
                <Tag color={opt.color}>{opt.label}</Tag>
              ),
            }))}
          />
        </Form.Item>

        <Form.Item
          label="Rationale"
          required
          help={!rationale.trim() ? 'Rationale is required' : undefined}
          validateStatus={!rationale.trim() ? 'error' : undefined}
        >
          <TextArea
            value={rationale}
            onChange={(e) => setRationale(e.target.value)}
            rows={4}
            placeholder="Explain the reasoning behind this decision..."
          />
        </Form.Item>

        {showWarning && (
          <Alert
            type="warning"
            showIcon
            message="Warning"
            description={`You are recording a ${decisionType} decision without success criteria being met. Are you sure you want to proceed? Click Submit again to confirm.`}
            style={{ marginBottom: 16 }}
          />
        )}

        {createMutation.isError && (
          <Alert
            type="error"
            message="Failed to record decision. Please try again."
            showIcon
            style={{ marginBottom: 16 }}
          />
        )}

        <Button
          type="primary"
          htmlType="submit"
          icon={<SendOutlined />}
          loading={createMutation.isPending}
        >
          {showWarning ? 'Confirm Submit' : 'Submit Decision'}
        </Button>
      </Form>

      {decisions.length > 0 && (
        <>
          <Divider />
          <Title level={5}>Decision History</Title>
          <Timeline
            items={decisions.map((decision) => {
              const option = decisionOptions.find((opt) => opt.value === decision.decision_type);
              return {
                key: decision.id,
                color: option?.color || 'gray',
                children: (
                  <Space direction="vertical" size={4}>
                    <Space>
                      <Tag color={option?.color || 'default'}>
                        {decision.decision_type.toUpperCase()}
                      </Tag>
                      <Text type="secondary">
                        {new Date(decision.created_at).toLocaleDateString()}
                      </Text>
                    </Space>
                    <Text>{decision.rationale}</Text>
                    <Text type="secondary" style={{ fontSize: '0.85rem' }}>
                      Reviewer: <strong>{decision.reviewer_name}</strong>
                    </Text>
                  </Space>
                ),
              };
            })}
          />
        </>
      )}
    </Card>
  );
}
