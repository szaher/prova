import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Form,
  Input,
  Select,
  DatePicker,
  Tag,
  Button,
  Steps,
  Spin,
  Alert,
  Row,
  Col,
  message,
} from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { businessApi } from '../../services/api';
import type { GTMStrategy } from '../../types';

interface GTMCanvasProps {
  experimentId: string;
  canEdit: boolean;
}

const READINESS_LEVELS = ['concept', 'prototype', 'beta', 'ga_ready', 'launched'];
const READINESS_LABELS: Record<string, string> = {
  concept: 'Concept',
  prototype: 'Prototype',
  beta: 'Beta',
  ga_ready: 'GA Ready',
  launched: 'Launched',
};

const PRICING_OPTIONS = [
  { value: 'freemium', label: 'Freemium' },
  { value: 'subscription', label: 'Subscription' },
  { value: 'usage_based', label: 'Usage Based' },
  { value: 'one_time', label: 'One Time' },
  { value: 'enterprise', label: 'Enterprise License' },
  { value: 'internal', label: 'Internal (No Pricing)' },
];

interface FormValues {
  target_audience?: string;
  value_proposition?: string;
  pricing_model?: string;
  readiness_level: string;
  launch_timeline_start?: dayjs.Dayjs;
  launch_timeline_end?: dayjs.Dayjs;
}

export function GTMCanvas({ experimentId, canEdit }: GTMCanvasProps) {
  const queryClient = useQueryClient();
  const [form] = Form.useForm<FormValues>();
  const [messageApi, contextHolder] = message.useMessage();

  const [channels, setChannels] = useState<string[]>([]);
  const [channelInput, setChannelInput] = useState('');
  const [partnerships, setPartnerships] = useState<string[]>([]);
  const [partnershipInput, setPartnershipInput] = useState('');

  const { data, isLoading, isError } = useQuery({
    queryKey: ['gtm-strategy', experimentId],
    queryFn: () => businessApi.getGTMStrategy(experimentId),
  });

  useEffect(() => {
    if (data) {
      form.setFieldsValue({
        target_audience: data.target_audience || undefined,
        value_proposition: data.value_proposition || undefined,
        pricing_model: data.pricing_model || undefined,
        readiness_level: data.readiness_level || 'concept',
        launch_timeline_start: data.launch_timeline_start
          ? dayjs(data.launch_timeline_start)
          : undefined,
        launch_timeline_end: data.launch_timeline_end
          ? dayjs(data.launch_timeline_end)
          : undefined,
      });
      setChannels(data.channels || []);
      setPartnerships(data.key_partnerships || []);
    }
  }, [data, form]);

  const upsertMutation = useMutation({
    mutationFn: (payload: Partial<GTMStrategy>) =>
      businessApi.upsertGTMStrategy(experimentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['gtm-strategy', experimentId] });
      messageApi.success('GTM strategy saved successfully');
    },
    onError: () => {
      messageApi.error('Failed to save GTM strategy');
    },
  });

  const handleSave = () => {
    const values = form.getFieldsValue();
    upsertMutation.mutate({
      target_audience: values.target_audience || undefined,
      value_proposition: values.value_proposition || undefined,
      channels: channels.length > 0 ? channels : undefined,
      pricing_model: values.pricing_model || undefined,
      key_partnerships: partnerships.length > 0 ? partnerships : undefined,
      launch_timeline_start: values.launch_timeline_start
        ? values.launch_timeline_start.format('YYYY-MM-DD')
        : undefined,
      launch_timeline_end: values.launch_timeline_end
        ? values.launch_timeline_end.format('YYYY-MM-DD')
        : undefined,
      readiness_level: values.readiness_level,
    });
  };

  const addChannel = () => {
    const trimmed = channelInput.trim();
    if (trimmed && !channels.includes(trimmed)) {
      setChannels([...channels, trimmed]);
      setChannelInput('');
    }
  };

  const removeChannel = (ch: string) => {
    setChannels(channels.filter((c) => c !== ch));
  };

  const addPartnership = () => {
    const trimmed = partnershipInput.trim();
    if (trimmed && !partnerships.includes(trimmed)) {
      setPartnerships([...partnerships, trimmed]);
      setPartnershipInput('');
    }
  };

  const removePartnership = (p: string) => {
    setPartnerships(partnerships.filter((x) => x !== p));
  };

  if (isLoading) {
    return (
      <div style={{ padding: 40, textAlign: 'center' }}>
        <Spin tip="Loading GTM strategy..." />
      </div>
    );
  }

  if (isError) {
    return <Alert type="error" message="Failed to load GTM strategy data." showIcon />;
  }

  const readinessLevel = Form.useWatch('readiness_level', form) || 'concept';
  const currentStep = READINESS_LEVELS.indexOf(readinessLevel);

  return (
    <>
      {contextHolder}
      <Form
        form={form}
        layout="vertical"
        disabled={!canEdit}
        initialValues={{ readiness_level: 'concept' }}
      >
        {/* Readiness Progress */}
        <Card title="Readiness Level" size="small" style={{ marginBottom: 16 }}>
          <Steps
            current={currentStep >= 0 ? currentStep : 0}
            size="small"
            items={READINESS_LEVELS.map((lvl) => ({
              title: READINESS_LABELS[lvl],
            }))}
            style={{ marginBottom: 16 }}
          />
          <Form.Item name="readiness_level" label="Current Level" style={{ maxWidth: 200, marginBottom: 0 }}>
            <Select
              options={READINESS_LEVELS.map((lvl) => ({
                value: lvl,
                label: READINESS_LABELS[lvl],
              }))}
            />
          </Form.Item>
        </Card>

        <Row gutter={16}>
          {/* Target Audience */}
          <Col span={12}>
            <Card title="Target Audience" size="small" style={{ marginBottom: 16 }}>
              <Form.Item name="target_audience" style={{ marginBottom: 0 }}>
                <Input.TextArea
                  rows={4}
                  placeholder="Describe your target audience..."
                />
              </Form.Item>
            </Card>
          </Col>

          {/* Value Proposition */}
          <Col span={12}>
            <Card title="Value Proposition" size="small" style={{ marginBottom: 16 }}>
              <Form.Item name="value_proposition" style={{ marginBottom: 0 }}>
                <Input.TextArea
                  rows={4}
                  placeholder="What unique value does this deliver?"
                />
              </Form.Item>
            </Card>
          </Col>
        </Row>

        {/* Channels */}
        <Card title="Channels" size="small" style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: channels.length > 0 ? 12 : 0 }}>
            {channels.map((ch) => (
              <Tag
                key={ch}
                color="blue"
                closable={canEdit}
                onClose={() => removeChannel(ch)}
                style={{ marginBottom: 4 }}
              >
                {ch}
              </Tag>
            ))}
          </div>
          {canEdit && (
            <Input.Search
              value={channelInput}
              onChange={(e) => setChannelInput(e.target.value)}
              onSearch={addChannel}
              onPressEnter={(e) => {
                e.preventDefault();
                addChannel();
              }}
              placeholder="Add a channel..."
              enterButton={<PlusOutlined />}
              style={{ maxWidth: 300 }}
            />
          )}
        </Card>

        <Row gutter={16}>
          {/* Pricing Model */}
          <Col span={12}>
            <Form.Item label="Pricing Model" name="pricing_model">
              <Select
                placeholder="Select pricing model"
                options={PRICING_OPTIONS}
                allowClear
              />
            </Form.Item>
          </Col>
        </Row>

        {/* Key Partnerships */}
        <Card title="Key Partnerships" size="small" style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: partnerships.length > 0 ? 12 : 0 }}>
            {partnerships.map((p) => (
              <Tag
                key={p}
                color="gold"
                closable={canEdit}
                onClose={() => removePartnership(p)}
                style={{ marginBottom: 4 }}
              >
                {p}
              </Tag>
            ))}
          </div>
          {canEdit && (
            <Input.Search
              value={partnershipInput}
              onChange={(e) => setPartnershipInput(e.target.value)}
              onSearch={addPartnership}
              onPressEnter={(e) => {
                e.preventDefault();
                addPartnership();
              }}
              placeholder="Add a partnership..."
              enterButton={<PlusOutlined />}
              style={{ maxWidth: 300 }}
            />
          )}
        </Card>

        {/* Launch Timeline */}
        <Card title="Launch Timeline" size="small" style={{ marginBottom: 16 }}>
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item label="Start Date" name="launch_timeline_start">
                <DatePicker style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item label="End Date" name="launch_timeline_end">
                <DatePicker style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>
        </Card>

        {canEdit && (
          <Form.Item>
            <Button
              type="primary"
              onClick={handleSave}
              loading={upsertMutation.isPending}
            >
              Save GTM Strategy
            </Button>
          </Form.Item>
        )}
      </Form>
    </>
  );
}
