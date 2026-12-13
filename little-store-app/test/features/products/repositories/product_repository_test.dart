import 'package:flutter_test/flutter_test.dart';
import 'package:little_store_app/src/common/constants/api_constant.dart';
import 'package:little_store_app/src/common/patterns/result_pattern.dart';
import 'package:little_store_app/src/common/services/connection_service.dart';
import 'package:little_store_app/src/common/services/http_service.dart';
import 'package:little_store_app/src/features/products/exceptions/product_exception.dart';
import 'package:little_store_app/src/features/products/repositories/product_repository.dart';
import 'package:mocktail/mocktail.dart';

class MockConnectionService extends Mock implements ConnectionService {}

class MockHttpService extends Mock implements HttpService {}

void main() {
  late MockConnectionService mockConnection;
  late MockHttpService mockHttp;
  late ProductRepositoryImpl repository;

  setUp(() {
    mockConnection = MockConnectionService();
    mockHttp = MockHttpService();
    repository = ProductRepositoryImpl(
      connectionService: mockConnection,
      httpService: mockHttp,
    );
    when(() => mockConnection.checkConnection()).thenAnswer((_) async {});
  });

  test('findProducts retorna lista em HTTP 200', () async {
    when(() => mockConnection.isConnected).thenReturn(true);
    when(() => mockHttp.getData(path: ApiConstant.products)).thenAnswer(
      (_) async => (
        statusCode: 200,
        data: [
          {
            'id': 1,
            'name': 'Item',
            'description': 'D',
            'price': 9.99,
            'createdAt': '2026-01-01T00:00:00.000Z',
            'updatedAt': '2026-01-01T00:00:00.000Z',
          },
        ],
        error: null,
      ),
    );

    final result = await repository.findProducts();

    expect(result, isA<SuccessResult>());
    expect((result as SuccessResult).value, hasLength(1));
  });

  test('findProducts com busca codifica query na URL', () async {
    when(() => mockConnection.isConnected).thenReturn(true);
    final searchPath = '${ApiConstant.products}?search=cafe+gelo';
    when(() => mockHttp.getData(path: searchPath)).thenAnswer(
      (_) async => (statusCode: 200, data: [], error: null),
    );

    await repository.findProducts(search: 'cafe gelo');

    verify(() => mockHttp.getData(path: searchPath)).called(1);
  });

  test('addToCart retorna erro quando offline', () async {
    when(() => mockConnection.isConnected).thenReturn(false);

    final result = await repository.addToCart(productId: 1);

    expect(result, isA<ErrorResult>());
    expect(
      (result as ErrorResult).error,
      isA<ProductException>(),
    );
  });
}