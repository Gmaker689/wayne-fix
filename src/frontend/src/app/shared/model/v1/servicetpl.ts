import { Service } from './service';

export class ServiceTpl {
  id: number;
  name: string;
  serviceId: number;
  template: string;
  description: string;
  deleted: boolean;
  user: string;
  createTime: Date;
  updateTime?: Date;
  service: Service;
}
