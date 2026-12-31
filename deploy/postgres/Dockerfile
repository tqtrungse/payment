FROM postgres:18-alpine

# pg_cron built-in from postgres:19, so we need to build from source for older version.
RUN apk add --no-cache --virtual .pgcron-build git build-base \
    && git clone --depth 1 --branch v1.6.7 https://github.com/citusdata/pg_cron.git /tmp/pg_cron \
    && make -C /tmp/pg_cron -j"$(nproc)" with_llvm=no \
    && make -C /tmp/pg_cron install with_llvm=no \
    && rm -rf /tmp/pg_cron \
    && apk del .pgcron-build