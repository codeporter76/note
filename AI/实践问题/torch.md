### Conv2d
```
nn.Conv2d(in_channels=3, out_channels=32, kernel_size=3)
```
- in_channels: 输入通道数，原始图像的通道一般有两种：R(red)G(gray)B(blue)，和 灰度，
- out_channels: 输出特征图的通道数，等于卷积核的数量。示例：out_channels=64表示使用64个不同的卷积核，输出64个特征图。 out_channels的数量越多，提出的特征的越多，计算量越大。





### spectral_norm
用于实现谱归一化（Spectral Normalization） 的函数，主要用于稳定GAN（生成对抗网络）的训练。

- 稳定GAN训练：通过限制判别器的Lipschitz常数，防止梯度爆炸
- 提升生成质量：使GAN训练更稳定，从而生成更高质量的样本
- 控制模型容量：限制网络层的谱范数，间接控制模型复杂度
```
def spectral_norm(
    module: T_module,
    name: str = "weight",
    n_power_iterations: int = 1,
    eps: float = 1e-12,
    dim: Optional[int] = None,
)
```


