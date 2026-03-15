import React, { useState } from 'react';
import {
  Steps, Form, Input, Button, Card, Row, Col, Space, Typography,
  Descriptions, Tag, DatePicker, Divider, InputNumber,
} from 'antd';
import {
  FileTextOutlined, ExperimentOutlined, DashboardOutlined,
  CheckCircleOutlined, ArrowLeftOutlined, ArrowRightOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import type { CreateExperimentRequest } from '../../types';

const { TextArea } = Input;
const { Title, Text, Paragraph } = Typography;

interface ExperimentFormProps {
  onSubmit: (data: CreateExperimentRequest) => void;
  isLoading?: boolean;
}

interface InitialMetric {
  name: string;
  unit: string;
  baseline_value: string;
  target_value: string;
  measurement_description: string;
}

const STEPS = [
  { title: 'Basics', icon: <FileTextOutlined /> },
  { title: 'Hypothesis', icon: <ExperimentOutlined /> },
  { title: 'Metrics', icon: <DashboardOutlined /> },
  { title: 'Review', icon: <CheckCircleOutlined /> },
];

export const ExperimentForm: React.FC<ExperimentFormProps> = ({
  onSubmit,
  isLoading = false,
}) => {
  const [currentStep, setCurrentStep] = useState(0);
  const [formData, setFormData] = useState<CreateExperimentRequest>({
    title: '',
    problem_statement: '',
    team: '',
    hypothesis: {
      statement: '',
      success_criteria: '',
      failure_criteria: '',
    },
    intended_review_date: '',
  });

  const [initialMetric, setInitialMetric] = useState<InitialMetric>({
    name: '',
    unit: '',
    baseline_value: '',
    target_value: '',
    measurement_description: '',
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [visited, setVisited] = useState<Set<number>>(new Set([0]));

  const handleInputChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
    if (errors[name]) {
      setErrors((prev) => { const n = { ...prev }; delete n[name]; return n; });
    }
  };

  const handleHypothesisChange = (
    e: React.ChangeEvent<HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      hypothesis: { ...prev.hypothesis, [name]: value },
    }));
    if (errors[`hypothesis.${name}`]) {
      setErrors((prev) => { const n = { ...prev }; delete n[`hypothesis.${name}`]; return n; });
    }
  };

  const handleMetricChange = (field: keyof InitialMetric, value: string) => {
    setInitialMetric((prev) => ({ ...prev, [field]: value }));
  };

  const validateStep = (step: number): boolean => {
    const newErrors: Record<string, string> = {};

    if (step === 0) {
      if (!formData.title.trim()) newErrors.title = 'Title is required';
      if (!formData.problem_statement.trim()) newErrors.problem_statement = 'Problem statement is required';
      if (!formData.team.trim()) newErrors.team = 'Team is required';
    }

    if (step === 1) {
      if (!formData.hypothesis.statement.trim()) newErrors['hypothesis.statement'] = 'Hypothesis statement is required';
      if (!formData.hypothesis.success_criteria.trim()) newErrors['hypothesis.success_criteria'] = 'Success criteria is required';
      if (!formData.hypothesis.failure_criteria.trim()) newErrors['hypothesis.failure_criteria'] = 'Failure criteria is required';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleNext = () => {
    if (validateStep(currentStep)) {
      const nextStep = currentStep + 1;
      setCurrentStep(nextStep);
      setVisited((prev) => new Set(prev).add(nextStep));
    }
  };

  const handlePrev = () => {
    setCurrentStep((prev) => Math.max(0, prev - 1));
  };

  const handleStepClick = (step: number) => {
    // Allow clicking on visited steps or the next step
    if (visited.has(step) || step === currentStep + 1) {
      if (step > currentStep && !validateStep(currentStep)) return;
      setCurrentStep(step);
      setVisited((prev) => new Set(prev).add(step));
    }
  };

  const handleSubmit = () => {
    const submitData: CreateExperimentRequest = {
      ...formData,
      intended_review_date: formData.intended_review_date || undefined,
    };
    onSubmit(submitData);
  };

  const hasMetric = initialMetric.name.trim() !== '';

  const renderStepContent = () => {
    switch (currentStep) {
      case 0:
        return <StepBasics formData={formData} errors={errors} onChange={handleInputChange} isLoading={isLoading} />;
      case 1:
        return <StepHypothesis formData={formData} errors={errors} onChange={handleHypothesisChange} isLoading={isLoading} />;
      case 2:
        return (
          <StepMetrics
            metric={initialMetric}
            reviewDate={formData.intended_review_date || ''}
            onMetricChange={handleMetricChange}
            onReviewDateChange={(date) => setFormData((prev) => ({ ...prev, intended_review_date: date }))}
            isLoading={isLoading}
          />
        );
      case 3:
        return <StepReview formData={formData} metric={hasMetric ? initialMetric : null} />;
      default:
        return null;
    }
  };

  return (
    <div>
      <Steps
        current={currentStep}
        items={STEPS.map((step, index) => ({
          ...step,
          status: index < currentStep ? 'finish' : index === currentStep ? 'process' : 'wait',
          disabled: !visited.has(index) && index !== currentStep + 1,
        }))}
        onChange={handleStepClick}
        style={{ marginBottom: 32 }}
        responsive={false}
      />

      <div style={{ minHeight: 360, marginBottom: 24 }}>
        {renderStepContent()}
      </div>

      <Divider style={{ margin: '16px 0' }} />

      <Row justify="space-between" align="middle">
        <Col>
          {currentStep > 0 && (
            <Button
              icon={<ArrowLeftOutlined />}
              onClick={handlePrev}
              disabled={isLoading}
              size="large"
            >
              Back
            </Button>
          )}
        </Col>
        <Col>
          <Space>
            {currentStep === STEPS.length - 2 && (
              <Button onClick={handleNext} disabled={isLoading} size="large">
                Skip Metrics
              </Button>
            )}
            {currentStep < STEPS.length - 1 ? (
              <Button
                type="primary"
                onClick={handleNext}
                disabled={isLoading}
                size="large"
              >
                Continue <ArrowRightOutlined />
              </Button>
            ) : (
              <Button
                type="primary"
                onClick={handleSubmit}
                loading={isLoading}
                size="large"
                icon={<CheckCircleOutlined />}
              >
                Create Experiment
              </Button>
            )}
          </Space>
        </Col>
      </Row>
    </div>
  );
};

// ─── Step 1: Basics ──────────────────────────────────────────────

interface StepBasicsProps {
  formData: CreateExperimentRequest;
  errors: Record<string, string>;
  onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => void;
  isLoading: boolean;
}

const StepBasics: React.FC<StepBasicsProps> = ({ formData, errors, onChange, isLoading }) => (
  <div>
    <Title level={4} style={{ marginBottom: 4 }}>What are you experimenting with?</Title>
    <Text type="secondary" style={{ display: 'block', marginBottom: 24 }}>
      Start with the basics. Give your experiment a clear title and describe the problem you're trying to solve.
    </Text>

    <Form layout="vertical">
      <Form.Item
        label="Experiment Title"
        required
        validateStatus={errors.title ? 'error' : undefined}
        help={errors.title}
      >
        <Input
          name="title"
          value={formData.title}
          onChange={onChange}
          disabled={isLoading}
          placeholder="e.g., LLM-Powered Customer Support Agent"
          size="large"
          maxLength={255}
          showCount
        />
      </Form.Item>

      <Form.Item
        label="Problem Statement"
        required
        validateStatus={errors.problem_statement ? 'error' : undefined}
        help={errors.problem_statement || 'What problem does this experiment address? Include data points if available.'}
      >
        <TextArea
          name="problem_statement"
          value={formData.problem_statement}
          onChange={onChange}
          disabled={isLoading}
          rows={5}
          placeholder="e.g., Our Tier-1 support handles 12,000 tickets/month with 4.2hr avg resolution. 68% are repetitive questions answerable from our knowledge base..."
        />
      </Form.Item>

      <Form.Item
        label="Team"
        required
        validateStatus={errors.team ? 'error' : undefined}
        help={errors.team}
      >
        <Input
          name="team"
          value={formData.team}
          onChange={onChange}
          disabled={isLoading}
          placeholder="e.g., AI Platform, Data Science, Growth Engineering"
          size="large"
        />
      </Form.Item>
    </Form>
  </div>
);

// ─── Step 2: Hypothesis ──────────────────────────────────────────

interface StepHypothesisProps {
  formData: CreateExperimentRequest;
  errors: Record<string, string>;
  onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => void;
  isLoading: boolean;
}

const StepHypothesis: React.FC<StepHypothesisProps> = ({ formData, errors, onChange, isLoading }) => (
  <div>
    <Title level={4} style={{ marginBottom: 4 }}>Define your hypothesis</Title>
    <Text type="secondary" style={{ display: 'block', marginBottom: 24 }}>
      A strong hypothesis is falsifiable with clear success and failure criteria. What do you believe will happen, and how will you know?
    </Text>

    <Form layout="vertical">
      <Form.Item
        label="Hypothesis Statement"
        required
        validateStatus={errors['hypothesis.statement'] ? 'error' : undefined}
        help={errors['hypothesis.statement'] || 'What do you believe to be true? State it clearly so it can be tested.'}
      >
        <TextArea
          name="statement"
          value={formData.hypothesis.statement}
          onChange={onChange}
          disabled={isLoading}
          rows={4}
          placeholder="e.g., An LLM agent trained on our knowledge base can auto-resolve at least 40% of Tier-1 support tickets with customer satisfaction comparable to human agents."
        />
      </Form.Item>

      <Row gutter={24}>
        <Col xs={24} md={12}>
          <Form.Item
            label={
              <Space>
                <Tag color="green">Pass</Tag>
                <span>Success Criteria</span>
              </Space>
            }
            required
            validateStatus={errors['hypothesis.success_criteria'] ? 'error' : undefined}
            help={errors['hypothesis.success_criteria']}
          >
            <TextArea
              name="success_criteria"
              value={formData.hypothesis.success_criteria}
              onChange={onChange}
              disabled={isLoading}
              rows={4}
              placeholder="e.g., Auto-resolution >= 40%; CSAT >= 4.0/5.0; resolution time < 15 min; escalation < 10%"
            />
          </Form.Item>
        </Col>
        <Col xs={24} md={12}>
          <Form.Item
            label={
              <Space>
                <Tag color="red">Fail</Tag>
                <span>Failure Criteria</span>
              </Space>
            }
            required
            validateStatus={errors['hypothesis.failure_criteria'] ? 'error' : undefined}
            help={errors['hypothesis.failure_criteria']}
          >
            <TextArea
              name="failure_criteria"
              value={formData.hypothesis.failure_criteria}
              onChange={onChange}
              disabled={isLoading}
              rows={4}
              placeholder="e.g., Auto-resolution < 25% OR CSAT < 3.5 OR escalation > 20%"
            />
          </Form.Item>
        </Col>
      </Row>
    </Form>
  </div>
);

// ─── Step 3: Metrics & Review Date ──────────────────────────────

interface StepMetricsProps {
  metric: InitialMetric;
  reviewDate: string;
  onMetricChange: (field: keyof InitialMetric, value: string) => void;
  onReviewDateChange: (date: string) => void;
  isLoading: boolean;
}

const StepMetrics: React.FC<StepMetricsProps> = ({
  metric, reviewDate, onMetricChange, onReviewDateChange, isLoading,
}) => (
  <div>
    <Title level={4} style={{ marginBottom: 4 }}>Measurement & Timeline</Title>
    <Text type="secondary" style={{ display: 'block', marginBottom: 24 }}>
      Define your primary metric to track progress. You can add more metrics later. Set a review date to keep the experiment on track.
    </Text>

    <Card
      title="Primary Metric"
      size="small"
      style={{ marginBottom: 24 }}
      extra={<Tag>Optional</Tag>}
    >
      <Form layout="vertical">
        <Row gutter={16}>
          <Col xs={24} sm={14}>
            <Form.Item label="Metric Name">
              <Input
                value={metric.name}
                onChange={(e) => onMetricChange('name', e.target.value)}
                disabled={isLoading}
                placeholder="e.g., Auto-Resolution Rate"
                size="large"
              />
            </Form.Item>
          </Col>
          <Col xs={24} sm={10}>
            <Form.Item label="Unit">
              <Input
                value={metric.unit}
                onChange={(e) => onMetricChange('unit', e.target.value)}
                disabled={isLoading}
                placeholder="e.g., %, ms, USD"
                size="large"
              />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={16}>
          <Col xs={24} sm={12}>
            <Form.Item label="Baseline Value" help="Where you're starting from">
              <InputNumber
                value={metric.baseline_value ? Number(metric.baseline_value) : undefined}
                onChange={(val) => onMetricChange('baseline_value', val !== null ? String(val) : '')}
                disabled={isLoading}
                placeholder="e.g., 0"
                style={{ width: '100%' }}
                size="large"
              />
            </Form.Item>
          </Col>
          <Col xs={24} sm={12}>
            <Form.Item label="Target Value" help="What success looks like">
              <InputNumber
                value={metric.target_value ? Number(metric.target_value) : undefined}
                onChange={(val) => onMetricChange('target_value', val !== null ? String(val) : '')}
                disabled={isLoading}
                placeholder="e.g., 40"
                style={{ width: '100%' }}
                size="large"
              />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item label="How will you measure this?">
          <TextArea
            value={metric.measurement_description}
            onChange={(e) => onMetricChange('measurement_description', e.target.value)}
            disabled={isLoading}
            rows={2}
            placeholder="e.g., Percentage of Tier-1 tickets fully resolved by LLM without human intervention"
          />
        </Form.Item>
      </Form>
    </Card>

    <Card title="Review Schedule" size="small">
      <Form layout="vertical">
        <Form.Item label="Intended Review Date" help="When should this experiment be reviewed? You'll get reminders as this date approaches.">
          <DatePicker
            value={reviewDate ? dayjs(reviewDate) : null}
            onChange={(date) => onReviewDateChange(date ? date.format('YYYY-MM-DD') : '')}
            disabled={isLoading}
            size="large"
            style={{ width: '100%' }}
            disabledDate={(current) => current && current < dayjs().startOf('day')}
          />
        </Form.Item>
      </Form>
    </Card>
  </div>
);

// ─── Step 4: Review ─────────────────────────────────────────────

interface StepReviewProps {
  formData: CreateExperimentRequest;
  metric: InitialMetric | null;
}

const StepReview: React.FC<StepReviewProps> = ({ formData, metric }) => (
  <div>
    <Title level={4} style={{ marginBottom: 4 }}>Review your experiment</Title>
    <Text type="secondary" style={{ display: 'block', marginBottom: 24 }}>
      Everything look good? You can go back to any step to make changes before submitting.
    </Text>

    <Card title="Experiment Details" size="small" style={{ marginBottom: 16 }}>
      <Descriptions column={1} size="small" labelStyle={{ fontWeight: 600, width: 160 }}>
        <Descriptions.Item label="Title">{formData.title}</Descriptions.Item>
        <Descriptions.Item label="Team">{formData.team}</Descriptions.Item>
        {formData.intended_review_date && (
          <Descriptions.Item label="Review Date">
            {dayjs(formData.intended_review_date).format('MMMM D, YYYY')}
          </Descriptions.Item>
        )}
      </Descriptions>
      <Divider style={{ margin: '12px 0' }} />
      <Text strong style={{ display: 'block', marginBottom: 4 }}>Problem Statement</Text>
      <Paragraph style={{ whiteSpace: 'pre-wrap', color: '#555', marginBottom: 0 }}>
        {formData.problem_statement}
      </Paragraph>
    </Card>

    <Card title="Hypothesis" size="small" style={{ marginBottom: 16 }}>
      <Text strong style={{ display: 'block', marginBottom: 4 }}>Statement</Text>
      <Paragraph style={{ whiteSpace: 'pre-wrap', color: '#555' }}>
        {formData.hypothesis.statement}
      </Paragraph>

      <Row gutter={16}>
        <Col xs={24} md={12}>
          <Card size="small" style={{ backgroundColor: '#f6ffed', borderColor: '#b7eb8f' }}>
            <Text strong style={{ color: '#52c41a' }}>Success Criteria</Text>
            <Paragraph style={{ whiteSpace: 'pre-wrap', marginBottom: 0, marginTop: 4 }}>
              {formData.hypothesis.success_criteria}
            </Paragraph>
          </Card>
        </Col>
        <Col xs={24} md={12}>
          <Card size="small" style={{ backgroundColor: '#fff2f0', borderColor: '#ffccc7' }}>
            <Text strong style={{ color: '#ff4d4f' }}>Failure Criteria</Text>
            <Paragraph style={{ whiteSpace: 'pre-wrap', marginBottom: 0, marginTop: 4 }}>
              {formData.hypothesis.failure_criteria}
            </Paragraph>
          </Card>
        </Col>
      </Row>
    </Card>

    {metric && (
      <Card title="Primary Metric" size="small" style={{ marginBottom: 16 }}>
        <Descriptions column={{ xs: 1, sm: 2 }} size="small" labelStyle={{ fontWeight: 600 }}>
          <Descriptions.Item label="Name">{metric.name}</Descriptions.Item>
          <Descriptions.Item label="Unit">{metric.unit || '—'}</Descriptions.Item>
          <Descriptions.Item label="Baseline">{metric.baseline_value || '—'}</Descriptions.Item>
          <Descriptions.Item label="Target">{metric.target_value || '—'}</Descriptions.Item>
          {metric.measurement_description && (
            <Descriptions.Item label="Measurement" span={2}>
              {metric.measurement_description}
            </Descriptions.Item>
          )}
        </Descriptions>
      </Card>
    )}

    {!metric && (
      <Card size="small" style={{ marginBottom: 16, backgroundColor: '#fffbe6', borderColor: '#ffe58f' }}>
        <Text type="warning">
          No initial metric defined. You can add metrics after the experiment is created.
        </Text>
      </Card>
    )}
  </div>
);
