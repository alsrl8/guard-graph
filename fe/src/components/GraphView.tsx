import React, { useEffect, useRef, useState } from 'react';
import { Button, Typography, Spin, message } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import * as d3 from 'd3';
import api, { GraphData } from '../services/api';

const { Title } = Typography;

interface Node extends d3.SimulationNodeDatum {
  id: string;
  label: string;
  name: string;
}

interface Link extends d3.SimulationLinkDatum<Node> {
  type: string;
}

const GraphView: React.FC = () => {
  const svgRef = useRef<SVGSVGElement>(null);
  const [loading, setLoading] = useState(true);
  const [graphData, setGraphData] = useState<GraphData | null>(null);

  useEffect(() => {
    loadGraph();
  }, []);

  useEffect(() => {
    if (graphData && svgRef.current) {
      renderGraph();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [graphData]);

  const loadGraph = async () => {
    setLoading(true);
    try {
      const response = await api.getGraph();
      setGraphData(response.data);
    } catch (error) {
      message.error('Failed to load graph data');
      console.error('Failed to load graph:', error);
    } finally {
      setLoading(false);
    }
  };

  const renderGraph = () => {
    if (!graphData || !svgRef.current) return;

    const svg = d3.select(svgRef.current);
    svg.selectAll('*').remove();

    const width = 900;
    const height = 600;

    svg.attr('width', width).attr('height', height);

    const g = svg.append('g');

    const zoom = d3.zoom<SVGSVGElement, unknown>()
        .scaleExtent([0.1, 4])
        .on('zoom', (event) => {
          g.attr('transform', event.transform.toString());
        });

    svg.call(zoom);

    const colorScale = d3.scaleOrdinal<string>()
        .domain(['User', 'Role', 'Object', 'Organization', 'Document'])
        .range(['#1890ff', '#52c41a', '#faad14', '#722ed1', '#eb2f96']);

    const nodes: Node[] = graphData.nodes.map(node => ({
      id: node.id,
      label: node.label,
      name: node.props?.name || node.label,
    }));

    const links: Link[] = graphData.links.map(link => ({
      source: link.source,
      target: link.target,
      type: link.type,
    }));

    const simulation = d3.forceSimulation(nodes)
        .force('link', d3.forceLink<Node, Link>(links).id(d => d.id).distance(150))
        .force('charge', d3.forceManyBody<Node>().strength(-300))
        .force('center', d3.forceCenter(width / 2, height / 2))
        .force('collision', d3.forceCollide<Node>().radius(50));

    const link = g.append('g')
        .selectAll('line')
        .data(links)
        .enter()
        .append('line')
        .attr('stroke', '#666')
        .attr('stroke-width', 2)
        .attr('stroke-opacity', 0.6);

    const linkLabel = g.append('g')
        .selectAll('text')
        .data(links)
        .enter()
        .append('text')
        .attr('font-size', 10)
        .attr('fill', '#999')
        .attr('text-anchor', 'middle')
        .text(d => d.type);

    const node = g.append('g')
        .selectAll('circle')
        .data(nodes)
        .enter()
        .append('circle')
        .attr('r', 20)
        .attr('fill', d => colorScale(d.label))
        .attr('stroke', '#fff')
        .attr('stroke-width', 2)
        .call(d3.drag<SVGCircleElement, Node>()
            .on('start', (event, d) => {
              if (!event.active) simulation.alphaTarget(0.3).restart();
              d.fx = d.x;
              d.fy = d.y;
            })
            .on('drag', (event, d) => {
              d.fx = event.x;
              d.fy = event.y;
            })
            .on('end', (event, d) => {
              if (!event.active) simulation.alphaTarget(0);
              d.fx = null;
              d.fy = null;
            }));

    const nodeLabel = g.append('g')
        .selectAll('text')
        .data(nodes)
        .enter()
        .append('text')
        .attr('font-size', 12)
        .attr('fill', '#fff')
        .attr('text-anchor', 'middle')
        .attr('dy', 30)
        .text(d => d.name);

    simulation.on('tick', () => {
      link
          .attr('x1', d => (d.source as Node).x || 0)
          .attr('y1', d => (d.source as Node).y || 0)
          .attr('x2', d => (d.target as Node).x || 0)
          .attr('y2', d => (d.target as Node).y || 0);

      linkLabel
          .attr('x', d => ((d.source as Node).x! + (d.target as Node).x!) / 2)
          .attr('y', d => ((d.source as Node).y! + (d.target as Node).y!) / 2);

      node
          .attr('cx', d => d.x || 0)
          .attr('cy', d => d.y || 0);

      nodeLabel
          .attr('x', d => d.x || 0)
          .attr('y', d => d.y || 0);
    });
  };

  return (
      <div>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
          <Title level={2} style={{ color: 'white', margin: 0 }}>
            Permission Graph
          </Title>
          <Button
              type="primary"
              icon={<ReloadOutlined />}
              onClick={loadGraph}
              loading={loading}
          >
            Reload
          </Button>
        </div>

        {loading ? (
            <div style={{ textAlign: 'center', padding: '100px 0' }}>
              <Spin size="large" />
            </div>
        ) : (
            <div style={{
              background: '#1f1f1f',
              borderRadius: '8px',
              padding: '16px',
              display: 'flex',
              justifyContent: 'center',
            }}>
              <svg ref={svgRef} style={{ border: '1px solid #333' }} />
            </div>
        )}

        <div style={{ marginTop: 16, color: '#8c8c8c' }}>
          <div style={{ display: 'flex', gap: '24px', flexWrap: 'wrap' }}>
            <div><span style={{ color: '#1890ff' }}>●</span> User</div>
            <div><span style={{ color: '#52c41a' }}>●</span> Role</div>
            <div><span style={{ color: '#faad14' }}>●</span> Object</div>
            <div><span style={{ color: '#722ed1' }}>●</span> Organization</div>
            <div><span style={{ color: '#eb2f96' }}>●</span> Document</div>
          </div>
          <p style={{ marginTop: 16, fontSize: '12px' }}>
            Drag nodes to rearrange. Scroll to zoom. This graph shows the relationships between
            users, roles, and permissions stored in Neo4j.
          </p>
        </div>
      </div>
  );
};

export default GraphView;

