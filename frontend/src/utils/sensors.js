// 传感器工具

// 计步器
export class StepCounter {
  constructor() {
    this.steps = 0
    this.startTime = null
    this.isActive = false
  }

  // 开始计步
  start() {
    if (this.isActive) return
    this.isActive = true
    this.startTime = Date.now()
    this.steps = 0

    // 使用DeviceMotion API检测步数（简化实现）
    if (window.DeviceMotionEvent) {
      let lastAcceleration = null
      let stepThreshold = 0.5 // 加速度阈值

      window.addEventListener('devicemotion', (event) => {
        if (!this.isActive) return

        const acceleration = event.accelerationIncludingGravity
        if (!acceleration) return

        if (lastAcceleration) {
          const delta = Math.abs(acceleration.y - lastAcceleration.y)
          if (delta > stepThreshold) {
            this.steps++
            this.onStep?.(this.steps)
          }
        }
        lastAcceleration = { ...acceleration }
      })
    }
  }

  // 停止计步
  stop() {
    this.isActive = false
  }

  // 重置
  reset() {
    this.steps = 0
    this.startTime = Date.now()
  }

  // 获取步数
  getSteps() {
    return this.steps
  }

  // 步数变化回调
  onStep(callback) {
    this.onStep = callback
  }
}

// 健康数据收集
export class HealthDataCollector {
  constructor() {
    this.data = []
  }

  // 收集健康数据
  async collectHealthData() {
    const data = {
      timestamp: new Date().toISOString(),
      battery: null,
      network: null,
    }

    // 电池信息
    if (navigator.getBattery) {
      try {
        const battery = await navigator.getBattery()
        data.battery = {
          level: battery.level,
          charging: battery.charging,
          chargingTime: battery.chargingTime,
          dischargingTime: battery.dischargingTime
        }
      } catch (e) {
        console.warn('无法获取电池信息:', e)
      }
    }

    // 网络信息
    if (navigator.connection) {
      data.network = {
        effectiveType: navigator.connection.effectiveType,
        downlink: navigator.connection.downlink,
        rtt: navigator.connection.rtt,
        saveData: navigator.connection.saveData
      }
    }

    this.data.push(data)
    return data
  }

  // 获取健康数据
  getHealthData() {
    return this.data
  }

  // 清除数据
  clear() {
    this.data = []
  }
}

// 环境数据收集
export class EnvironmentDataCollector {
  constructor() {
    this.data = []
  }

  // 收集环境数据
  async collectEnvironmentData() {
    const data = {
      timestamp: new Date().toISOString(),
      temperature: null,
      humidity: null,
      pressure: null,
      light: null,
    }

    // 温度（需要硬件支持，这里模拟）
    if (window.DeviceOrientationEvent) {
      // 某些设备可能提供环境传感器数据
      // 这里简化处理
    }

    // 光线传感器（需要硬件支持）
    if ('AmbientLightSensor' in window) {
      try {
        const sensor = new AmbientLightSensor()
        sensor.onreading = () => {
          data.light = sensor.illuminance
        }
        sensor.start()
      } catch (e) {
        console.warn('无法获取光线数据:', e)
      }
    }

    this.data.push(data)
    return data
  }

  // 获取环境数据
  getEnvironmentData() {
    return this.data
  }

  // 清除数据
  clear() {
    this.data = []
  }
}

// 检查传感器支持
export function checkSensorSupport() {
  return {
    geolocation: !!navigator.geolocation,
    deviceMotion: !!window.DeviceMotionEvent,
    deviceOrientation: !!window.DeviceOrientationEvent,
    battery: !!navigator.getBattery,
    connection: !!navigator.connection,
    ambientLight: 'AmbientLightSensor' in window,
  }
}

