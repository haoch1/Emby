import { mount } from 'svelte';
import './styles/tokens.css';
import './styles/base.css';
import './styles/components.css';
import App from './App.svelte';

const target = document.getElementById('app');
if (!target) throw new Error('缺少应用挂载节点');
mount(App, { target });
