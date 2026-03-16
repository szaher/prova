import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import {
  List,
  Select,
  DatePicker,
  Pagination,
  Empty,
  Spin,
  Space,
  Tag,
  Typography,
} from 'antd';
import {
  ExperimentOutlined,
  SwapOutlined,
  CheckCircleOutlined,
  DollarOutlined,
  PaperClipOutlined,
  UserSwitchOutlined,
  BulbOutlined,
  RiseOutlined,
  LikeOutlined,
  LineChartOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { timelineApi } from '../../services/api';
import type {
  ActivityEventType,
  ActivityEntityType,
  ActivityEvent,
  ActivityListParams,
} from '../../types';

dayjs.extend(relativeTime);

const { Text } = Typography;
const { RangePicker } = DatePicker;

const EVENT_TYPE_OPTIONS: { value: ActivityEventType | ''; label: string }[] = [
  { value: '', label: 'All Events' },
  { value: 'experiment_created', label: 'Experiment Created' },
  { value: 'status_changed', label: 'Status Changed' },
  { value: 'decision_recorded', label: 'Decision Recorded' },
  { value: 'spend_added', label: 'Spend Added' },
  { value: 'artifact_added', label: 'Artifact Added' },
  { value: 'owner_changed', label: 'Owner Changed' },
  { value: 'idea_submitted', label: 'Idea Submitted' },
  { value: 'idea_stage_transition', label: 'Stage Transition' },
  { value: 'idea_vote_milestone', label: 'Vote Milestone' },
  { value: 'metric_updated', label: 'Metric Updated' },
];

const ENTITY_TYPE_OPTIONS: { value: ActivityEntityType | ''; label: string }[] = [
  { value: '', label: 'All Entities' },
  { value: 'experiment', label: 'Experiments' },
  { value: 'idea', label: 'Ideas' },
];

const TIME_PRESETS = [
  { label: 'Today', value: 'today' },
  { label: 'Last 7 days', value: '7d' },
  { label: 'Last 30 days', value: '30d' },
  { label: 'Last 90 days', value: '90d' },
];

const eventTypeIcons: Record<ActivityEventType, React.ReactNode> = {
  experiment_created: <ExperimentOutlined style={{ color: '#1890ff' }} />,
  status_changed: <SwapOutlined style={{ color: '#fa8c16' }} />,
  decision_recorded: <CheckCircleOutlined style={{ color: '#52c41a' }} />,
  spend_added: <DollarOutlined style={{ color: '#eb2f96' }} />,
  artifact_added: <PaperClipOutlined style={{ color: '#722ed1' }} />,
  owner_changed: <UserSwitchOutlined style={{ color: '#13c2c2' }} />,
  idea_submitted: <BulbOutlined style={{ color: '#faad14' }} />,
  idea_stage_transition: <RiseOutlined style={{ color: '#2f54eb' }} />,
  idea_vote_milestone: <LikeOutlined style={{ color: '#f5222d' }} />,
  metric_updated: <LineChartOutlined style={{ color: '#389e0d' }} />,
};

const eventTypeColors: Record<ActivityEventType, string> = {
  experiment_created: 'blue',
  status_changed: 'orange',
  decision_recorded: 'green',
  spend_added: 'magenta',
  artifact_added: 'purple',
  owner_changed: 'cyan',
  idea_submitted: 'gold',
  idea_stage_transition: 'geekblue',
  idea_vote_milestone: 'red',
  metric_updated: 'lime',
};

export function TimelineActivityFeed() {
  const navigate = useNavigate();
  const [eventType, setEventType] = useState<ActivityEventType | ''>('');
  const [entityType, setEntityType] = useState<ActivityEntityType | ''>('');
  const [dateRange, setDateRange] = useState<[dayjs.Dayjs, dayjs.Dayjs] | null>(null);
  const [page, setPage] = useState(1);
  const perPage = 25;

  const params: ActivityListParams = {
    page,
    per_page: perPage,
    ...(eventType && { event_type: eventType }),
    ...(entityType && { entity_type: entityType }),
    ...(dateRange && {
      from: dateRange[0].format('YYYY-MM-DD'),
      to: dateRange[1].format('YYYY-MM-DD'),
    }),
  };

  const { data, isLoading } = useQuery({
    queryKey: ['timeline-activity', params],
    queryFn: () => timelineApi.listActivity(params),
  });

  const handlePreset = (preset: string) => {
    const now = dayjs();
    let from: dayjs.Dayjs;
    switch (preset) {
      case 'today':
        from = now.startOf('day');
        break;
      case '7d':
        from = now.subtract(7, 'day');
        break;
      case '30d':
        from = now.subtract(30, 'day');
        break;
      case '90d':
        from = now.subtract(90, 'day');
        break;
      default:
        return;
    }
    setDateRange([from, now]);
    setPage(1);
  };

  const handleEntityClick = (event: ActivityEvent) => {
    if (event.entity_type === 'experiment') {
      navigate(`/experiments/${event.entity_id}`);
    } else {
      navigate(`/ideas/${event.entity_id}`);
    }
  };

  return (
    <div>
      <Space wrap style={{ marginBottom: 16 }}>
        <Select
          value={eventType}
          onChange={(v) => { setEventType(v); setPage(1); }}
          options={EVENT_TYPE_OPTIONS}
          style={{ width: 180 }}
          placeholder="Event type"
        />
        <Select
          value={entityType}
          onChange={(v) => { setEntityType(v); setPage(1); }}
          options={ENTITY_TYPE_OPTIONS}
          style={{ width: 140 }}
          placeholder="Entity type"
        />
        <RangePicker
          value={dateRange}
          onChange={(dates) => {
            setDateRange(dates as [dayjs.Dayjs, dayjs.Dayjs] | null);
            setPage(1);
          }}
        />
        <Space size="small">
          {TIME_PRESETS.map((p) => (
            <Tag
              key={p.value}
              style={{ cursor: 'pointer' }}
              onClick={() => handlePreset(p.value)}
            >
              {p.label}
            </Tag>
          ))}
        </Space>
      </Space>

      <Spin spinning={isLoading}>
        {data && data.events.length === 0 ? (
          <Empty description="No activity events found for the selected filters" />
        ) : (
          <>
            <List
              dataSource={data?.events ?? []}
              renderItem={(event: ActivityEvent) => (
                <List.Item>
                  <List.Item.Meta
                    avatar={eventTypeIcons[event.event_type]}
                    title={
                      <Space>
                        <a onClick={() => handleEntityClick(event)}>
                          {event.entity_title}
                        </a>
                        <Tag color={eventTypeColors[event.event_type]}>
                          {event.event_type.replace(/_/g, ' ')}
                        </Tag>
                      </Space>
                    }
                    description={
                      <Space direction="vertical" size={0}>
                        <Text>{event.summary}</Text>
                        <Text type="secondary">
                          {event.actor_name} &middot; {dayjs(event.created_at).fromNow()}
                        </Text>
                      </Space>
                    }
                  />
                </List.Item>
              )}
            />
            {data && data.total > perPage && (
              <div style={{ textAlign: 'center', marginTop: 16 }}>
                <Pagination
                  current={page}
                  pageSize={perPage}
                  total={data.total}
                  onChange={(p) => setPage(p)}
                  showSizeChanger={false}
                />
              </div>
            )}
          </>
        )}
      </Spin>
    </div>
  );
}
