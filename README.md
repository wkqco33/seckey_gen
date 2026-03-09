# seckey-gen 🔑

`seckey-gen`은 API 키나 시크릿(Secret) 키를 암호학적으로 안전하게 생성해주는 간단하고 강력한 Go 기반 CLI 유틸리티입니다.

## 🚀 주요 기능

- **보안 중심**: Go의 `crypto/rand`를 사용하여 암호학적으로 안전한 무작위 문자열을 생성합니다.
- **맞춤형 생성**: 원하는 길이와 사용하고자 하는 문자셋(Charset)을 직접 지정할 수 있습니다.
- **URL Safe**: 생성된 키를 URL 파라미터 등에서 바로 사용할 수 있도록 URL 인코딩 옵션을 제공합니다.
- **편의성**: 생성 즉시 시스템 클립보드에 복사할 수 있는 옵션을 제공합니다.
- **현대적인 출력**: 시각적으로 직관적이고 깔끔한 터미널 출력을 제공합니다.

## 📦 설치 방법

### 1. ppm (Private Package Manager) 사용 (권장)

이 프로젝트는 `ppm`과 호환됩니다. 다음과 같이 간단하게 설치할 수 있습니다.

```bash
ppm install wkqco/seckey-gen
```

### 2. 수동 빌드

시스템에 Go(1.24 이상 권장)가 설치되어 있어야 합니다.

```bash
git clone https://github.com/wkqco/seckey-gen.git
cd seckey_gen
make build
# 생성된 바이너리를 PATH에 추가하거나 바로 사용
./seckey-gen
```

## 🛠 사용 가이드

### 기본 사용법

32자리의 영문 대소문자 및 숫자로 구성된 키를 생성합니다.

```bash
seckey-gen
```

### 길이 지정 생성

`-l` 또는 `--length` 플래그를 사용하여 길이를 조절합니다.

```bash
seckey-gen -l 16
```

### 커스텀 문자셋 사용

`-c` 또는 `--charset` 플래그로 특정 문자들만 포함된 키를 생성합니다.

```bash
seckey-gen -c "ABCDEF12345!@#$" -l 24
```

### URL 인코딩 및 클립보드 복사

`-u` (URL Encode) 및 `-C` (Copy) 플래그를 조합하여 사용할 수 있습니다.

```bash
seckey-gen -l 40 -u -C
```

## 📋 옵션 (Flags)

| 단축 | 긴 옵션 | 설명 | 기본값 |
| :--- | :--- | :--- | :--- |
| `-l` | `--length` | 생성할 키의 길이 | `32` |
| `-c` | `--charset` | 사용할 커스텀 문자셋 | 영문/숫자 조합 |
| `-u` | `--url-encode`| 생성된 키를 URL 인코딩하여 출력 | `false` |
| `-C` | `--copy` | 생성된 키를 클립보드에 즉시 복사 | `false` |
| `-h` | `--help` | 도움말 출력 | - |

## 🛠 개발 관리 (Makefile)

개발 및 유지보수를 위해 다음과 같은 `make` 명령어를 지원합니다.

- `make build`: 프로젝트 빌드
- `make test`: 단위 테스트 실행
- `make fmt`: 코드 포매팅
- `make clean`: 빌드 파일 정리
- `make all`: 전체 프로세스(정리, 포매팅, 테스트, 빌드) 실행

## ⚖️ 라이선스

이 프로젝트는 MIT 라이선스를 따릅니다.
