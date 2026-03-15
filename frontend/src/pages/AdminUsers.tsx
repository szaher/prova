import { Typography, Card } from 'antd';
import { UserManagement } from '../components/UserManagement';

const { Title } = Typography;

export function AdminUsers() {
  return (
    <div style={{ padding: '24px', maxWidth: '1400px', margin: '0 auto' }}>
      <Title level={2}>User Management</Title>
      <Card>
        <UserManagement />
      </Card>
    </div>
  );
}

export default AdminUsers;
