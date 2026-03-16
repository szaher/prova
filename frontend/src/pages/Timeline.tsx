import { Tabs, Typography } from 'antd';
import { TimelineActivityFeed } from '../components/TimelineActivityFeed';
import { LifecycleTimeline } from '../components/LifecycleTimeline';
import { PipelineProgression } from '../components/PipelineProgression';

const { Title } = Typography;

export function TimelinePage() {
  const items = [
    {
      key: 'activity',
      label: 'Activity',
      children: <TimelineActivityFeed />,
    },
    {
      key: 'lifecycle',
      label: 'Lifecycle',
      children: <LifecycleTimeline />,
    },
    {
      key: 'pipeline',
      label: 'Pipeline',
      children: <PipelineProgression />,
    },
  ];

  return (
    <div style={{ padding: 24 }}>
      <Title level={3}>Timeline</Title>
      <Tabs defaultActiveKey="activity" items={items} />
    </div>
  );
}
