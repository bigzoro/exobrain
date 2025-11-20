// Capacitor 工具函数
// 可选导入 Capacitor（如果未安装则使用降级方案）
let Capacitor: any = null
let Camera: any = null
let Filesystem: any = null
let Directory: any = null
let Encoding: any = null
let LocalNotifications: any = null
let Share: any = null
let Clipboard: any = null

// 动态加载 Capacitor（使用全局变量检查，避免 Vite 构建时解析）
async function loadCapacitor() {
  if (Capacitor) return // 已加载
  
  // 检查是否在全局作用域中可用
  if (typeof window !== 'undefined' && (window as any).Capacitor) {
    Capacitor = (window as any).Capacitor
    Camera = (window as any).CapacitorCamera
    Filesystem = (window as any).CapacitorFilesystem?.Filesystem
    Directory = (window as any).CapacitorFilesystem?.Directory
    Encoding = (window as any).CapacitorFilesystem?.Encoding
    LocalNotifications = (window as any).CapacitorLocalNotifications
    Share = (window as any).CapacitorShare
    Clipboard = (window as any).CapacitorClipboard
    return
  }
  
  // 尝试动态导入（如果可用）
  try {
    // @ts-ignore - 可选依赖，可能不存在
    const capacitorCore = await import('@capacitor/core')
    // 检查是否是虚拟模块
    if (capacitorCore.__isVirtualModule || capacitorCore.default?.__isVirtualModule || 
        (capacitorCore.Capacitor && capacitorCore.Capacitor.__isVirtualModule)) {
      // 这是虚拟模块，跳过
      console.warn('Capacitor 未安装，某些原生功能将不可用')
      return
    }
    Capacitor = capacitorCore.Capacitor
    // @ts-ignore
    const capacitorCamera = await import('@capacitor/camera')
    Camera = capacitorCamera.Camera
    // @ts-ignore
    const capacitorFilesystem = await import('@capacitor/filesystem')
    Filesystem = capacitorFilesystem.Filesystem
    Directory = capacitorFilesystem.Directory
    Encoding = capacitorFilesystem.Encoding
    // @ts-ignore
    const capacitorLocalNotifications = await import('@capacitor/local-notifications')
    LocalNotifications = capacitorLocalNotifications.LocalNotifications
    // @ts-ignore
    const capacitorShare = await import('@capacitor/share')
    Share = capacitorShare.Share
    // @ts-ignore
    const capacitorClipboard = await import('@capacitor/clipboard')
    Clipboard = capacitorClipboard.Clipboard
  } catch (e) {
    // Capacitor 未安装，使用降级方案
    console.warn('Capacitor 未安装，某些原生功能将不可用')
  }
}

// 延迟加载，避免阻塞
if (typeof window !== 'undefined') {
  loadCapacitor().catch(() => {})
}

/**
 * 检查是否在原生应用中运行
 */
export function isNativePlatform(): boolean {
  return Capacitor ? Capacitor.isNativePlatform() : false;
}

/**
 * 检查平台类型
 */
export function getPlatform(): 'ios' | 'android' | 'web' {
  return Capacitor ? (Capacitor.getPlatform() as 'ios' | 'android' | 'web') : 'web';
}

/**
 * 拍照功能
 */
export async function takePicture(): Promise<{ dataUrl: string; path?: string } | null> {
  await loadCapacitor()
  if (!Camera) {
    console.warn('Camera 不可用，使用浏览器文件选择')
    return null
  }
  try {
    const image = await Camera.getPhoto({
      quality: 90,
      allowEditing: false,
      resultType: 'DataUrl',
      source: 'CAMERA',
    });
    
    return {
      dataUrl: image.dataUrl || '',
      path: image.path,
    };
  } catch (error) {
    console.error('拍照失败:', error);
    return null;
  }
}

/**
 * 从相册选择图片
 */
export async function pickImage(): Promise<{ dataUrl: string; path?: string } | null> {
  await loadCapacitor()
  if (!Camera) {
    console.warn('Camera 不可用，使用浏览器文件选择')
    return null
  }
  try {
    const image = await Camera.getPhoto({
      quality: 90,
      allowEditing: false,
      resultType: 'DataUrl',
      source: 'PHOTOLIBRARY',
    });
    
    return {
      dataUrl: image.dataUrl || '',
      path: image.path,
    };
  } catch (error) {
    console.error('选择图片失败:', error);
    return null;
  }
}

/**
 * 保存文件到本地
 */
export async function saveFile(data: string, filename: string, directory: any = null): Promise<boolean> {
  await loadCapacitor()
  if (!Filesystem || !Directory) {
    // 降级到浏览器下载
    const blob = new Blob([data], { type: 'text/plain' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    URL.revokeObjectURL(url)
    return true
  }
  try {
    await Filesystem.writeFile({
      path: filename,
      data: data,
      directory: directory || Directory.Data,
      encoding: Encoding.UTF8,
    });
    return true;
  } catch (error) {
    console.error('保存文件失败:', error);
    return false;
  }
}

/**
 * 读取本地文件
 */
export async function readFile(filename: string, directory: any = null): Promise<string | null> {
  await loadCapacitor()
  if (!Filesystem || !Directory || !Encoding) {
    return null
  }
  try {
    const result = await Filesystem.readFile({
      path: filename,
      directory: directory || Directory.Data,
      encoding: Encoding.UTF8,
    });
    return result.data as string;
  } catch (error) {
    console.error('读取文件失败:', error);
    return null;
  }
}

/**
 * 显示本地通知
 */
export async function showLocalNotification(title: string, body: string, id?: number): Promise<boolean> {
  await loadCapacitor()
  if (!LocalNotifications) {
    // 降级到浏览器通知
    if ('Notification' in window && Notification.permission === 'granted') {
      new Notification(title, { body })
      return true
    }
    return false
  }
  try {
    // 请求通知权限
    const permission = await LocalNotifications.requestPermissions();
    if (permission.display !== 'granted') {
      console.warn('通知权限未授予');
      return false;
    }

    await LocalNotifications.schedule({
      notifications: [
        {
          title: title,
          body: body,
          id: id || Date.now(),
          sound: 'beep.wav',
          attachments: undefined,
          actionTypeId: '',
          extra: null,
        },
      ],
    });
    return true;
  } catch (error) {
    console.error('显示通知失败:', error);
    return false;
  }
}

/**
 * 分享内容
 */
export async function shareContent(title: string, text: string, url?: string): Promise<boolean> {
  await loadCapacitor()
  if (!Share) {
    // 降级到 Web Share API
    if (navigator.share) {
      try {
        await navigator.share({ title, text, url })
        return true
      } catch (e) {
        return false
      }
    }
    return false
  }
  try {
    await Share.share({
      title: title,
      text: text,
      url: url,
      dialogTitle: '分享',
    });
    return true;
  } catch (error) {
    // 用户取消分享不算错误
    if (error.message !== 'User canceled') {
      console.error('分享失败:', error);
    }
    return false;
  }
}

/**
 * 复制到剪贴板
 */
export async function copyToClipboard(text: string): Promise<boolean> {
  await loadCapacitor()
  if (!Clipboard) {
    // 降级到 Clipboard API
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch (e) {
      return false
    }
  }
  try {
    await Clipboard.write({
      string: text,
    });
    return true;
  } catch (error) {
    console.error('复制失败:', error);
    return false;
  }
}

/**
 * 从剪贴板读取
 */
export async function readFromClipboard(): Promise<string | null> {
  await loadCapacitor()
  if (!Clipboard) {
    // 降级到 Clipboard API
    try {
      const text = await navigator.clipboard.readText()
      return text
    } catch (e) {
      return null
    }
  }
  try {
    const result = await Clipboard.read();
    return result.value || null;
  } catch (error) {
    console.error('读取剪贴板失败:', error);
    return null;
  }
}

