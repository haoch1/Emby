import { mount } from 'svelte';
import './styles/tokens.css';
import './styles/reset.css';
import './styles/surfaces.css';
import App from './App.svelte';

const target = document.getElementById('app');
if (!target) throw new Error('缺少应用挂载节点');
mount(App, { target });
