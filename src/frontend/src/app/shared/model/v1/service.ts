import { App } from './app';

export class Service {
  id: number;
  name: string;
  metaData: string;
  deleted: boolean;
  appId: number;
  user: string;
  createTime: Date;
  updateTime: Date;
  app: App;
  order: number;
  description: string;
}
