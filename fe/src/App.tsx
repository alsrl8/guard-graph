import React, { useState } from 'react';
import { ConfigProvider, Layout, Menu, theme } from 'antd';
import {
  DashboardOutlined,
  TeamOutlined,
  FileTextOutlined,
  SafetyOutlined,
  PartitionOutlined,
} from '@ant-design/icons';
import Dashboard from './components/Dashboard';
import Users from './components/Users';
import Documents from './components/Documents';
import Policies from './components/Policies';
import GraphView from './components/GraphView';
import './App.css';

const { Header, Sider, Content } = Layout;

type MenuKey = 'dashboard' | 'users' | 'documents' | 'policies' | 'graph';

const App: React.FC = () => {
  const [selectedKey, setSelectedKey] = useState<MenuKey>('dashboard');

  const menuItems = [
    { key: 'dashboard', icon: <DashboardOutlined />, label: 'Dashboard' },
    { key: 'users', icon: <TeamOutlined />, label: 'Users' },
    { key: 'documents', icon: <FileTextOutlined />, label: 'Documents' },
    { key: 'policies', icon: <SafetyOutlined />, label: 'Policies' },
    { key: 'graph', icon: <PartitionOutlined />, label: 'Graph View' },
  ];

  const renderContent = () => {
    switch (selectedKey) {
      case 'dashboard':
        return <Dashboard />;
      case 'users':
        return <Users />;
      case 'documents':
        return <Documents />;
      case 'policies':
        return <Policies />;
      case 'graph':
        return <GraphView />;
      default:
        return <Dashboard />;
    }
  };

  return (
    <ConfigProvider
      theme={{
        algorithm: theme.darkAlgorithm,
        token: {
          colorPrimary: '#1890ff',
        },
      }}
    >
      <Layout style={{ minHeight: '100vh' }}>
        <Header style={{ display: 'flex', alignItems: 'center', padding: '0 24px' }}>
          <div style={{ 
            color: 'white', 
            fontSize: '24px', 
            fontWeight: 'bold',
            marginRight: '48px'
          }}>
            🛡️ GuardGraph
          </div>
        </Header>
        <Layout>
          <Sider width={200}>
            <Menu
              mode="inline"
              selectedKeys={[selectedKey]}
              items={menuItems}
              onClick={({ key }) => setSelectedKey(key as MenuKey)}
              style={{ height: '100%', borderRight: 0 }}
            />
          </Sider>
          <Layout style={{ padding: '24px' }}>
            <Content
              style={{
                padding: 24,
                margin: 0,
                minHeight: 280,
                background: '#141414',
                borderRadius: '8px',
              }}
            >
              {renderContent()}
            </Content>
          </Layout>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
};

export default App;
