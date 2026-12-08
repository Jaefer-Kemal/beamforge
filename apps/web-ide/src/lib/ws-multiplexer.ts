'use client';

import { getOrchestratorWsUrl } from './orchestratorConfig';

export type WSConnectionStatus = 'connecting' | 'connected' | 'disconnected' | 'fallback_sim';

export interface WSResponseFrame {
  channel: number;
  type: string;
  id?: string;
  payload: any;
}

class WSMultiplexer {
  private static readonly MAX_RECONNECT_ATTEMPTS = 3;
  private ws: WebSocket | null = null;
  private status: WSConnectionStatus = 'disconnected';
  private statusListeners: Array<(status: WSConnectionStatus) => void> = [];
  private messageListeners: Array<(frame: WSResponseFrame) => void> = [];
  private reconnectTimer: NodeJS.Timeout | null = null;
  private heartbeatTimer: NodeJS.Timeout | null = null;
  private lastPongAt: number = 0;
  private reconnectAttempts: number = 0;
  private url: string = getOrchestratorWsUrl();

  constructor() {
    // Lazy connection: only connect when an active IDE or execution view calls connect()
  }

  public connect(): void {
    if (typeof window === 'undefined') return;
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
      return;
    }
    this.reconnectAttempts = 0;
    this.initConnection();
  }

  public disconnect(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.stopHeartbeat();
    if (this.ws) {
      try {
        this.ws.onclose = null;
        this.ws.onerror = null;
        this.ws.close();
      } catch {}
      this.ws = null;
    }
    this.updateStatus('disconnected');
  }

  public onStatusChange(callback: (status: WSConnectionStatus) => void): () => void {
    this.statusListeners.push(callback);
    callback(this.status);
    return () => {
      this.statusListeners = this.statusListeners.filter((cb) => cb !== callback);
    };
  }

  public onMessage(callback: (frame: WSResponseFrame) => void): () => void {
    this.messageListeners.push(callback);
    return () => {
      this.messageListeners = this.messageListeners.filter((cb) => cb !== callback);
    };
  }

  public isConnected(): boolean {
    return this.status === 'connected';
  }

  public sendTerminalCommand(command: string): void {
    this.sendFrame(1, 'command', { command });
  }

  public syncFiles(files: Record<string, string>): void {
    this.sendFrame(2, 'sync', { files });
  }

  public triggerLiveKillProcess(pid: string): void {
    this.sendFrame(4, 'kill_process', { pid });
  }

  public triggerLiveXmppHandshake(): void {
    this.sendFrame(4, 'xmpp_handshake', {});
  }

  public triggerLiveVerification(exerciseId: string, files: Record<string, string>, visibleTests?: any[]): string | null {
    return this.sendFrame(5, 'run_verification', { exercise_id: exerciseId, files, visible_tests: visibleTests || [] });
  }

  private sendFrame(channel: number, type: string, payload: any): string | null {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return null;
    }
    const id = `req-${Date.now()}-${Math.random().toString(36).substr(2, 5)}`;
    const frame = {
      channel,
      type,
      id,
      payload,
    };
    try {
      this.ws.send(JSON.stringify(frame));
      return id;
    } catch {
      return null;
    }
  }

  private initConnection(): void {
    if (typeof window === 'undefined') return;

    try {
      this.updateStatus('connecting');
      this.url = getOrchestratorWsUrl();
      const ws = new WebSocket(this.url);
      this.ws = ws;

      ws.onopen = () => {
        if (this.ws !== ws) return;
        this.reconnectAttempts = 0;
        this.lastPongAt = Date.now();
        this.updateStatus('connected');
        if (this.reconnectTimer) {
          clearTimeout(this.reconnectTimer);
          this.reconnectTimer = null;
        }
        this.startHeartbeat();
      };

      ws.onmessage = (event) => {
        if (this.ws !== ws) return;
        try {
          const frame: WSResponseFrame = JSON.parse(event.data);
          if (frame.channel === 0 && frame.type === 'pong') {
            this.lastPongAt = Date.now();
            return;
          }
          this.messageListeners.forEach((cb) => cb(frame));
        } catch {
          // Ignore invalid frames silently
        }
      };

      ws.onclose = () => {
        if (this.ws !== ws) return;
        this.stopHeartbeat();
        this.updateStatus('disconnected');
        this.scheduleReconnect();
      };

      ws.onerror = () => {
        if (this.ws !== ws) return;
        this.stopHeartbeat();
        this.updateStatus('disconnected');
      };
    } catch {
      this.stopHeartbeat();
      this.updateStatus('disconnected');
      this.scheduleReconnect();
    }
  }

  private startHeartbeat(): void {
    this.stopHeartbeat();
    // Keep-alive heartbeat every 25s prevents Render's 100s proxy timeout from dropping the stream
    this.heartbeatTimer = setInterval(() => {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        if (this.lastPongAt > 0 && Date.now() - this.lastPongAt > 65000) {
          // Half-open proxy socket: force clean reconnect
          this.disconnect();
          this.connect();
          return;
        }
        this.sendFrame(0, 'ping', { ts: Date.now() });
      }
    }, 25000);
  }

  private stopHeartbeat(): void {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  private updateStatus(newStatus: WSConnectionStatus): void {
    this.status = newStatus;
    this.statusListeners.forEach((cb) => cb(newStatus));
  }

  private scheduleReconnect(): void {
    if (this.reconnectTimer) return;
    if (this.reconnectAttempts >= WSMultiplexer.MAX_RECONNECT_ATTEMPTS) {
      // Free-tier connection cap or sleep reached: stop spamming connections and enter fallback mode
      this.updateStatus('fallback_sim');
      return;
    }
    // Exponential backoff: 3s, 6s, 12s...
    const delay = Math.min(20000, Math.round(3000 * Math.pow(2, this.reconnectAttempts)));
    this.reconnectAttempts++;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.initConnection();
    }, delay);
  }
}

export const wsMux = new WSMultiplexer();
