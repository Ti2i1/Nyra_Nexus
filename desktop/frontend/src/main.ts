import { mount } from 'svelte';
import App from './App.svelte';
import '../../../docs/implementation-1.0/design/arctic-bloom.css';
import './app.css';

mount(App, { target: document.getElementById('app')! });
