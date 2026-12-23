FROM sentinel-tools AS build
WORKDIR /src
COPY . .
RUN make sensor && CGO_ENABLED=0 go build -trimpath -o /sentinel .
FROM scratch
WORKDIR /app
COPY --from=build /sentinel /app/sentinel
COPY --from=build /src/lab.o /src/rules.yaml /app/
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
USER 65532:65532
ENTRYPOINT ["/app/sentinel"]
