import React, { useEffect, useState } from 'react';
import { Card, Row, Col, Statistic, Typography } from 'antd';
import { TeamOutlined, FileTextOutlined, BankOutlined } from '@ant-design/icons';
import api, { Stats } from '../services/api';

const { Title } = Typography;

const Dashboard: React.FC = () => {
  const [stats, setStats] = useState<Stats>({
    organizations: 0,
    users: 0,
    documents: 0,
  });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadStats();
  }, []);

  const loadStats = async () => {
    try {
      const response = await api.getStats();
      setStats(response.data);
    } catch (error) {
      console.error('Failed to load stats:', error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Title level={2} style={{ color: 'white', marginBottom: 24 }}>
        Dashboard
      </Title>
      
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={8}>
          <Card bordered={false} style={{ background: '#1f1f1f' }}>
            <Statistic
              title={<span style={{ color: '#8c8c8c' }}>Organizations</span>}
              value={stats.organizations}
              prefix={<BankOutlined />}
              valueStyle={{ color: '#1890ff' }}
              loading={loading}
            />
          </Card>
        </Col>
        
        <Col xs={24} sm={12} lg={8}>
          <Card bordered={false} style={{ background: '#1f1f1f' }}>
            <Statistic
              title={<span style={{ color: '#8c8c8c' }}>Users</span>}
              value={stats.users}
              prefix={<TeamOutlined />}
              valueStyle={{ color: '#52c41a' }}
              loading={loading}
            />
          </Card>
        </Col>
        
        <Col xs={24} sm={12} lg={8}>
          <Card bordered={false} style={{ background: '#1f1f1f' }}>
            <Statistic
              title={<span style={{ color: '#8c8c8c' }}>Documents</span>}
              value={stats.documents}
              prefix={<FileTextOutlined />}
              valueStyle={{ color: '#faad14' }}
              loading={loading}
            />
          </Card>
        </Col>
      </Row>

      <Card 
        bordered={false} 
        style={{ background: '#1f1f1f', marginTop: 24 }}
        title={<span style={{ color: 'white' }}>About GuardGraph</span>}
      >
        <Typography.Paragraph style={{ color: '#8c8c8c' }}>
          GuardGraph is a policy-based permission management system built with Casbin and Neo4j.
          It provides:
        </Typography.Paragraph>
        <ul style={{ color: '#8c8c8c' }}>
          <li>RBAC (Role-Based Access Control) with Casbin</li>
          <li>Multi-tenant document management</li>
          <li>Visual permission graph with Neo4j</li>
          <li>User blacklisting and permission delegation</li>
        </ul>
      </Card>
    </div>
  );
};

export default Dashboard;
